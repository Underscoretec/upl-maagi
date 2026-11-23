-- Migration: Seed default document templates
-- Purpose: Seed all 11 default document templates into the database so the API
--          no longer relies on filesystem loading. Uses dollar-quoting to avoid
--          single-quote escaping in HTML content.
-- Date: 2026-03-19

-- +goose Up
-- +goose StatementBegin

-- Template: Default Invoice Template (invoice)
INSERT INTO documents_management.templates (
    id, tenant_id, name, document_type, description,
    html_template, css_content, version_number,
    is_default, is_active, is_system_template,
    created_at, updated_at, created_by
) VALUES (
    'ce2eef7a-0196-4608-a242-769b43eaf5bf',
    '00000000-0000-0000-0000-000000000001',
    'Default Invoice Template',
    'invoice',
    'System default invoice template with professional layout',
    $tpl_invoice$<!DOCTYPE html>
<html lang="{{language}}">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Invoice {{data.invoiceNumber}}</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        
        body {
            font-family: 'Helvetica Neue', Arial, sans-serif;
            font-size: 12px;
            line-height: 1.6;
            color: #333;
            padding: 40px;
        }
        
        .header {
            display: flex;
            justify-content: space-between;
            align-items: flex-start;
            margin-bottom: 40px;
            padding-bottom: 20px;
            border-bottom: 2px solid {{branding.primary_color}};
        }
        
        .company-info {
            flex: 1;
        }
        
        .company-logo img {
            max-height: 80px;
            max-width: 200px;
        }
        
        .company-name {
            font-size: 24px;
            font-weight: bold;
            color: {{branding.primary_color}};
            margin-bottom: 10px;
        }
        
        .company-details {
            color: #666;
            line-height: 1.8;
        }
        
        .invoice-title {
            text-align: right;
            flex: 1;
        }
        
        .invoice-title h1 {
            font-size: 36px;
            color: {{branding.primaryColor}};
            margin-bottom: 10px;
        }
        
        .invoice-meta {
            background: #f8f9fa;
            padding: 15px;
            border-radius: 5px;
            margin-bottom: 30px;
            display: grid;
            grid-template-columns: 1fr 1fr;
            gap: 20px;
        }
        
        .invoice-meta .section {
            padding: 10px;
        }
        
        .invoice-meta .label {
            font-weight: bold;
            color: #666;
            margin-bottom: 5px;
        }
        
        .invoice-meta .value {
            font-size: 14px;
            color: #333;
        }
        
        .billing-info {
            display: grid;
            grid-template-columns: 1fr 1fr;
            gap: 30px;
            margin-bottom: 30px;
        }
        
        .billing-section h3 {
            font-size: 14px;
            color: {{branding.primaryColor}};
            margin-bottom: 10px;
            text-transform: uppercase;
            letter-spacing: 1px;
        }
        
        .billing-section address {
            font-style: normal;
            line-height: 1.8;
            color: #666;
        }
        
        .items-table {
            width: 100%;
            border-collapse: collapse;
            margin-bottom: 30px;
        }
        
        .items-table thead {
            background: {{branding.primary_color}};
            color: white;
        }
        
        .items-table th {
            padding: 12px;
            text-align: left;
            font-weight: 600;
            text-transform: uppercase;
            font-size: 11px;
            letter-spacing: 0.5px;
        }
        
        .items-table th.text-right,
        .items-table td.text-right {
            text-align: right;
        }
        
        .items-table th.text-center,
        .items-table td.text-center {
            text-align: center;
        }
        
        .items-table tbody tr {
            border-bottom: 1px solid #e0e0e0;
        }
        
        .items-table tbody tr:hover {
            background: #f8f9fa;
        }
        
        .items-table td {
            padding: 12px;
            color: #555;
        }
        
        .item-description {
            color: #888;
            font-size: 11px;
            margin-top: 5px;
        }
        
        .totals-section {
            display: flex;
            justify-content: flex-end;
            margin-bottom: 30px;
        }
        
        .totals {
            width: 350px;
            background: #f8f9fa;
            padding: 20px;
            border-radius: 5px;
        }
        
        .totals-row {
            display: flex;
            justify-content: space-between;
            padding: 8px 0;
            border-bottom: 1px solid #e0e0e0;
        }
        
        .totals-row.total {
            font-size: 16px;
            font-weight: bold;
            color: {{branding.primary_color}};
            border-top: 2px solid {{branding.primaryColor}};
            border-bottom: none;
            padding-top: 15px;
            margin-top: 10px;
        }
        
        .notes-section {
            margin-bottom: 30px;
            padding: 20px;
            background: #fffbea;
            border-left: 4px solid #ffa500;
            border-radius: 5px;
        }
        
        .notes-section h4 {
            color: #666;
            margin-bottom: 10px;
            font-size: 13px;
            text-transform: uppercase;
        }
        
        .notes-section p {
            color: #555;
            line-height: 1.8;
        }
        
        .payment-terms {
            margin-bottom: 30px;
            padding: 20px;
            background: #e8f5e9;
            border-left: 4px solid #4caf50;
            border-radius: 5px;
        }
        
        .payment-terms h4 {
            color: #2e7d32;
            margin-bottom: 10px;
            font-size: 13px;
            text-transform: uppercase;
        }
        
        .payment-terms ul {
            list-style: none;
            padding-left: 0;
        }
        
        .payment-terms li {
            padding: 5px 0;
            color: #555;
        }
        
        .payment-terms li:before {
            content: "✓ ";
            color: #4caf50;
            font-weight: bold;
            margin-right: 8px;
        }
        
        .footer {
            text-align: center;
            padding-top: 30px;
            border-top: 2px solid #e0e0e0;
            color: #888;
            font-size: 11px;
        }
        
        .footer p {
            margin: 5px 0;
        }
        
        @media print {
            body {
                padding: 20px;
            }
            
            .items-table tbody tr:hover {
                background: none;
            }
        }
    </style>
</head>
<body>
    <div class="header">
        <div class="company-info">
            {{#if branding.logo_url}}
            <div class="company-logo">
                <img src="{{branding.logo_url}}" alt="{{branding.company_name}}">
            </div>
            {{/if}}
            <div class="company-name">{{branding.company_name}}</div>
            <div class="company-details">
                {{#if branding.address}}{{branding.address}}<br>{{/if}}
                {{#if branding.city}}{{branding.city}}, {{/if}}{{#if branding.state}}{{branding.state}} {{/if}}{{#if branding.zip_code}}{{branding.zip_code}}{{/if}}<br>
                {{#if branding.phone}}Phone: {{branding.phone}}<br>{{/if}}
                {{#if branding.email}}Email: {{branding.email}}{{/if}}
            </div>
        </div>
        
        <div class="invoice-title">
            <h1>INVOICE</h1>
        </div>
    </div>
    
    <div class="invoice-meta">
        <div class="section">
            <div class="label">Invoice Number</div>
            <div class="value">{{data.invoiceNumber}}</div>
        </div>
        <div class="section">
            <div class="label">Invoice Date</div>
            <div class="value">{{formatDate data.invoiceDate "DD MMM YYYY"}}</div>
        </div>
        <div class="section">
            <div class="label">Due Date</div>
            <div class="value">{{formatDate data.dueDate "DD MMM YYYY"}}</div>
        </div>
        <div class="section">
            <div class="label">Status</div>
            <div class="value">{{uppercase data.status}}</div>
        </div>
    </div>
    
    <div class="billing-info">
        <div class="billing-section">
            <h3>Bill To</h3>
            <address>
                <strong>{{data.customer.name}}</strong><br>
                {{#if data.customer.company}}{{data.customer.company}}<br>{{/if}}
                {{#if data.customer.address}}{{data.customer.address}}<br>{{/if}}
                {{#if data.customer.city}}{{data.customer.city}}, {{/if}}{{#if data.customer.state}}{{data.customer.state}} {{/if}}{{#if data.customer.zipCode}}{{data.customer.zipCode}}{{/if}}<br>
                {{#if data.customer.email}}{{data.customer.email}}<br>{{/if}}
                {{#if data.customer.phone}}{{data.customer.phone}}{{/if}}
            </address>
        </div>
        
        {{#if data.property}}
        <div class="billing-section">
            <h3>Property</h3>
            <address>
                <strong>{{data.property.address}}</strong><br>
                {{#if data.property.unit}}Unit: {{data.property.unit}}<br>{{/if}}
                {{data.property.city}}, {{data.property.state}} {{data.property.zipCode}}
            </address>
        </div>
        {{/if}}
    </div>
    
    <table class="items-table">
        <thead>
            <tr>
                <th style="width: 50%;">Description</th>
                <th class="text-center" style="width: 10%;">Quantity</th>
                <th class="text-right" style="width: 15%;">Unit Price</th>
                <th class="text-right" style="width: 10%;">Tax</th>
                <th class="text-right" style="width: 15%;">Amount</th>
            </tr>
        </thead>
        <tbody>
            {{#each data.items}}
            <tr>
                <td>
                    <strong>{{this.name}}</strong>
                    {{#if this.description}}
                    <div class="item-description">{{this.description}}</div>
                    {{/if}}
                </td>
                <td class="text-center">{{this.quantity}}</td>
                <td class="text-right">{{formatCurrency this.unitPrice data.currency}}</td>
                <td class="text-right">{{formatCurrency this.taxAmount data.currency}}</td>
                <td class="text-right">{{formatCurrency this.totalAmount data.currency}}</td>
            </tr>
            {{/each}}
        </tbody>
    </table>
    
    <div class="totals-section">
        <div class="totals">
            <div class="totals-row">
                <span>Subtotal:</span>
                <span>{{formatCurrency data.subtotal data.currency}}</span>
            </div>
            {{#if data.discount}}
            <div class="totals-row">
                <span>Discount:</span>
                <span>-{{formatCurrency data.discount data.currency}}</span>
            </div>
            {{/if}}
            {{#if data.taxAmount}}
            <div class="totals-row">
                <span>Tax:</span>
                <span>{{formatCurrency data.taxAmount data.currency}}</span>
            </div>
            {{/if}}
            <div class="totals-row total">
                <span>Total:</span>
                <span>{{formatCurrency data.total data.currency}}</span>
            </div>
            {{#if data.amountPaid}}
            <div class="totals-row">
                <span>Amount Paid:</span>
                <span>{{formatCurrency data.amountPaid data.currency}}</span>
            </div>
            <div class="totals-row total">
                <span>Balance Due:</span>
                <span>{{formatCurrency data.balanceDue data.currency}}</span>
            </div>
            {{/if}}
        </div>
    </div>
    
    {{#if data.notes}}
    <div class="notes-section">
        <h4>Notes</h4>
        <p>{{data.notes}}</p>
    </div>
    {{/if}}
    
    {{#if data.paymentTerms}}
    <div class="payment-terms">
        <h4>Payment Terms</h4>
        <ul>
            {{#each data.paymentTerms}}
            <li>{{this}}</li>
            {{/each}}
        </ul>
    </div>
    {{/if}}
    
    <div class="footer">
    {{#if branding.footer_text}}
    <p>{{branding.footer_text}}</p>
        {{/if}}
    <p>{{branding.company_name}} | {{branding.phone}} | {{branding.email}}</p>
    {{#if branding.website}}
    <p>{{branding.website}}</p>
        {{/if}}
    </div>
</body>
</html>$tpl_invoice$,
    '',
    1,
    false, true, true,
    CURRENT_TIMESTAMP, CURRENT_TIMESTAMP,
    '00000000-0000-0000-0000-000000000001'
) ON CONFLICT (id) DO NOTHING;

-- Version for invoice template
INSERT INTO documents_management.template_versions (
    id, template_id, version_number,
    html_template, css_content, changelog,
    status, published_at, created_at, created_by
) VALUES (
    gen_random_uuid(),
    'ce2eef7a-0196-4608-a242-769b43eaf5bf',
    1,
    $tpl_invoice$<!DOCTYPE html>
<html lang="{{language}}">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Invoice {{data.invoiceNumber}}</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        
        body {
            font-family: 'Helvetica Neue', Arial, sans-serif;
            font-size: 12px;
            line-height: 1.6;
            color: #333;
            padding: 40px;
        }
        
        .header {
            display: flex;
            justify-content: space-between;
            align-items: flex-start;
            margin-bottom: 40px;
            padding-bottom: 20px;
            border-bottom: 2px solid {{branding.primary_color}};
        }
        
        .company-info {
            flex: 1;
        }
        
        .company-logo img {
            max-height: 80px;
            max-width: 200px;
        }
        
        .company-name {
            font-size: 24px;
            font-weight: bold;
            color: {{branding.primary_color}};
            margin-bottom: 10px;
        }
        
        .company-details {
            color: #666;
            line-height: 1.8;
        }
        
        .invoice-title {
            text-align: right;
            flex: 1;
        }
        
        .invoice-title h1 {
            font-size: 36px;
            color: {{branding.primaryColor}};
            margin-bottom: 10px;
        }
        
        .invoice-meta {
            background: #f8f9fa;
            padding: 15px;
            border-radius: 5px;
            margin-bottom: 30px;
            display: grid;
            grid-template-columns: 1fr 1fr;
            gap: 20px;
        }
        
        .invoice-meta .section {
            padding: 10px;
        }
        
        .invoice-meta .label {
            font-weight: bold;
            color: #666;
            margin-bottom: 5px;
        }
        
        .invoice-meta .value {
            font-size: 14px;
            color: #333;
        }
        
        .billing-info {
            display: grid;
            grid-template-columns: 1fr 1fr;
            gap: 30px;
            margin-bottom: 30px;
        }
        
        .billing-section h3 {
            font-size: 14px;
            color: {{branding.primaryColor}};
            margin-bottom: 10px;
            text-transform: uppercase;
            letter-spacing: 1px;
        }
        
        .billing-section address {
            font-style: normal;
            line-height: 1.8;
            color: #666;
        }
        
        .items-table {
            width: 100%;
            border-collapse: collapse;
            margin-bottom: 30px;
        }
        
        .items-table thead {
            background: {{branding.primary_color}};
            color: white;
        }
        
        .items-table th {
            padding: 12px;
            text-align: left;
            font-weight: 600;
            text-transform: uppercase;
            font-size: 11px;
            letter-spacing: 0.5px;
        }
        
        .items-table th.text-right,
        .items-table td.text-right {
            text-align: right;
        }
        
        .items-table th.text-center,
        .items-table td.text-center {
            text-align: center;
        }
        
        .items-table tbody tr {
            border-bottom: 1px solid #e0e0e0;
        }
        
        .items-table tbody tr:hover {
            background: #f8f9fa;
        }
        
        .items-table td {
            padding: 12px;
            color: #555;
        }
        
        .item-description {
            color: #888;
            font-size: 11px;
            margin-top: 5px;
        }
        
        .totals-section {
            display: flex;
            justify-content: flex-end;
            margin-bottom: 30px;
        }
        
        .totals {
            width: 350px;
            background: #f8f9fa;
            padding: 20px;
            border-radius: 5px;
        }
        
        .totals-row {
            display: flex;
            justify-content: space-between;
            padding: 8px 0;
            border-bottom: 1px solid #e0e0e0;
        }
        
        .totals-row.total {
            font-size: 16px;
            font-weight: bold;
            color: {{branding.primary_color}};
            border-top: 2px solid {{branding.primaryColor}};
            border-bottom: none;
            padding-top: 15px;
            margin-top: 10px;
        }
        
        .notes-section {
            margin-bottom: 30px;
            padding: 20px;
            background: #fffbea;
            border-left: 4px solid #ffa500;
            border-radius: 5px;
        }
        
        .notes-section h4 {
            color: #666;
            margin-bottom: 10px;
            font-size: 13px;
            text-transform: uppercase;
        }
        
        .notes-section p {
            color: #555;
            line-height: 1.8;
        }
        
        .payment-terms {
            margin-bottom: 30px;
            padding: 20px;
            background: #e8f5e9;
            border-left: 4px solid #4caf50;
            border-radius: 5px;
        }
        
        .payment-terms h4 {
            color: #2e7d32;
            margin-bottom: 10px;
            font-size: 13px;
            text-transform: uppercase;
        }
        
        .payment-terms ul {
            list-style: none;
            padding-left: 0;
        }
        
        .payment-terms li {
            padding: 5px 0;
            color: #555;
        }
        
        .payment-terms li:before {
            content: "✓ ";
            color: #4caf50;
            font-weight: bold;
            margin-right: 8px;
        }
        
        .footer {
            text-align: center;
            padding-top: 30px;
            border-top: 2px solid #e0e0e0;
            color: #888;
            font-size: 11px;
        }
        
        .footer p {
            margin: 5px 0;
        }
        
        @media print {
            body {
                padding: 20px;
            }
            
            .items-table tbody tr:hover {
                background: none;
            }
        }
    </style>
</head>
<body>
    <div class="header">
        <div class="company-info">
            {{#if branding.logo_url}}
            <div class="company-logo">
                <img src="{{branding.logo_url}}" alt="{{branding.company_name}}">
            </div>
            {{/if}}
            <div class="company-name">{{branding.company_name}}</div>
            <div class="company-details">
                {{#if branding.address}}{{branding.address}}<br>{{/if}}
                {{#if branding.city}}{{branding.city}}, {{/if}}{{#if branding.state}}{{branding.state}} {{/if}}{{#if branding.zip_code}}{{branding.zip_code}}{{/if}}<br>
                {{#if branding.phone}}Phone: {{branding.phone}}<br>{{/if}}
                {{#if branding.email}}Email: {{branding.email}}{{/if}}
            </div>
        </div>
        
        <div class="invoice-title">
            <h1>INVOICE</h1>
        </div>
    </div>
    
    <div class="invoice-meta">
        <div class="section">
            <div class="label">Invoice Number</div>
            <div class="value">{{data.invoiceNumber}}</div>
        </div>
        <div class="section">
            <div class="label">Invoice Date</div>
            <div class="value">{{formatDate data.invoiceDate "DD MMM YYYY"}}</div>
        </div>
        <div class="section">
            <div class="label">Due Date</div>
            <div class="value">{{formatDate data.dueDate "DD MMM YYYY"}}</div>
        </div>
        <div class="section">
            <div class="label">Status</div>
            <div class="value">{{uppercase data.status}}</div>
        </div>
    </div>
    
    <div class="billing-info">
        <div class="billing-section">
            <h3>Bill To</h3>
            <address>
                <strong>{{data.customer.name}}</strong><br>
                {{#if data.customer.company}}{{data.customer.company}}<br>{{/if}}
                {{#if data.customer.address}}{{data.customer.address}}<br>{{/if}}
                {{#if data.customer.city}}{{data.customer.city}}, {{/if}}{{#if data.customer.state}}{{data.customer.state}} {{/if}}{{#if data.customer.zipCode}}{{data.customer.zipCode}}{{/if}}<br>
                {{#if data.customer.email}}{{data.customer.email}}<br>{{/if}}
                {{#if data.customer.phone}}{{data.customer.phone}}{{/if}}
            </address>
        </div>
        
        {{#if data.property}}
        <div class="billing-section">
            <h3>Property</h3>
            <address>
                <strong>{{data.property.address}}</strong><br>
                {{#if data.property.unit}}Unit: {{data.property.unit}}<br>{{/if}}
                {{data.property.city}}, {{data.property.state}} {{data.property.zipCode}}
            </address>
        </div>
        {{/if}}
    </div>
    
    <table class="items-table">
        <thead>
            <tr>
                <th style="width: 50%;">Description</th>
                <th class="text-center" style="width: 10%;">Quantity</th>
                <th class="text-right" style="width: 15%;">Unit Price</th>
                <th class="text-right" style="width: 10%;">Tax</th>
                <th class="text-right" style="width: 15%;">Amount</th>
            </tr>
        </thead>
        <tbody>
            {{#each data.items}}
            <tr>
                <td>
                    <strong>{{this.name}}</strong>
                    {{#if this.description}}
                    <div class="item-description">{{this.description}}</div>
                    {{/if}}
                </td>
                <td class="text-center">{{this.quantity}}</td>
                <td class="text-right">{{formatCurrency this.unitPrice data.currency}}</td>
                <td class="text-right">{{formatCurrency this.taxAmount data.currency}}</td>
                <td class="text-right">{{formatCurrency this.totalAmount data.currency}}</td>
            </tr>
            {{/each}}
        </tbody>
    </table>
    
    <div class="totals-section">
        <div class="totals">
            <div class="totals-row">
                <span>Subtotal:</span>
                <span>{{formatCurrency data.subtotal data.currency}}</span>
            </div>
            {{#if data.discount}}
            <div class="totals-row">
                <span>Discount:</span>
                <span>-{{formatCurrency data.discount data.currency}}</span>
            </div>
            {{/if}}
            {{#if data.taxAmount}}
            <div class="totals-row">
                <span>Tax:</span>
                <span>{{formatCurrency data.taxAmount data.currency}}</span>
            </div>
            {{/if}}
            <div class="totals-row total">
                <span>Total:</span>
                <span>{{formatCurrency data.total data.currency}}</span>
            </div>
            {{#if data.amountPaid}}
            <div class="totals-row">
                <span>Amount Paid:</span>
                <span>{{formatCurrency data.amountPaid data.currency}}</span>
            </div>
            <div class="totals-row total">
                <span>Balance Due:</span>
                <span>{{formatCurrency data.balanceDue data.currency}}</span>
            </div>
            {{/if}}
        </div>
    </div>
    
    {{#if data.notes}}
    <div class="notes-section">
        <h4>Notes</h4>
        <p>{{data.notes}}</p>
    </div>
    {{/if}}
    
    {{#if data.paymentTerms}}
    <div class="payment-terms">
        <h4>Payment Terms</h4>
        <ul>
            {{#each data.paymentTerms}}
            <li>{{this}}</li>
            {{/each}}
        </ul>
    </div>
    {{/if}}
    
    <div class="footer">
    {{#if branding.footer_text}}
    <p>{{branding.footer_text}}</p>
        {{/if}}
    <p>{{branding.company_name}} | {{branding.phone}} | {{branding.email}}</p>
    {{#if branding.website}}
    <p>{{branding.website}}</p>
        {{/if}}
    </div>
</body>
</html>$tpl_invoice$,
    '',
    'Initial template version seeded from database migration',
    'published',
    CURRENT_TIMESTAMP, CURRENT_TIMESTAMP,
    '00000000-0000-0000-0000-000000000001'
) ON CONFLICT (template_id, version_number) DO NOTHING;

-- Template: Default Owner Statement Template (statement)
INSERT INTO documents_management.templates (
    id, tenant_id, name, document_type, description,
    html_template, css_content, version_number,
    is_default, is_active, is_system_template,
    created_at, updated_at, created_by
) VALUES (
    'b2c3d4e5-f6a7-4b5c-9d0e-1f2a3b4c5d6e',
    '00000000-0000-0000-0000-000000000001',
    'Default Owner Statement Template',
    'statement',
    'System default owner financial statement template',
    $tpl_statement$<!DOCTYPE html>
<html lang="{{metadata.language}}">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Statement - {{data.statementPeriod}}</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        
        body {
            font-family: 'Helvetica Neue', Arial, sans-serif;
            font-size: 12px;
            line-height: 1.6;
            color: #333;
            padding: 40px;
        }
        
        .header {
            display: flex;
            justify-content: space-between;
            align-items: flex-start;
            margin-bottom: 40px;
            padding-bottom: 20px;
            border-bottom: 2px solid {{branding.primaryColor}};
        }
        
        .company-info {
            flex: 1;
        }
        
        .company-logo img {
            max-height: 80px;
            max-width: 200px;
        }
        
        .company-name {
            font-size: 24px;
            font-weight: bold;
            color: {{branding.primaryColor}};
            margin-bottom: 10px;
        }
        
        .company-details {
            color: #666;
            line-height: 1.8;
        }
        
        .statement-title {
            text-align: right;
            flex: 1;
        }
        
        .statement-title h1 {
            font-size: 36px;
            color: {{branding.primaryColor}};
            margin-bottom: 5px;
        }
        
        .statement-title .period {
            font-size: 14px;
            color: #666;
        }
        
        .account-summary {
            background: linear-gradient(135deg, {{branding.primaryColor}} 0%, {{branding.secondaryColor}} 100%);
            color: white;
            padding: 30px;
            border-radius: 10px;
            margin-bottom: 30px;
        }
        
        .account-summary h2 {
            font-size: 18px;
            margin-bottom: 20px;
        }
        
        .summary-grid {
            display: grid;
            grid-template-columns: repeat(3, 1fr);
            gap: 20px;
        }
        
        .summary-item {
            background: rgba(255, 255, 255, 0.1);
            padding: 15px;
            border-radius: 5px;
        }
        
        .summary-label {
            font-size: 11px;
            opacity: 0.8;
            margin-bottom: 5px;
            text-transform: uppercase;
            letter-spacing: 1px;
        }
        
        .summary-value {
            font-size: 24px;
            font-weight: bold;
        }
        
        .account-info {
            display: grid;
            grid-template-columns: 1fr 1fr;
            gap: 30px;
            margin-bottom: 30px;
        }
        
        .info-section h3 {
            font-size: 14px;
            color: {{branding.primaryColor}};
            margin-bottom: 10px;
            text-transform: uppercase;
            letter-spacing: 1px;
        }
        
        .info-section address {
            font-style: normal;
            line-height: 1.8;
            color: #666;
        }
        
        .transactions-section {
            margin-bottom: 30px;
        }
        
        .section-title {
            font-size: 18px;
            color: {{branding.primaryColor}};
            margin-bottom: 15px;
            padding-bottom: 10px;
            border-bottom: 2px solid #e0e0e0;
        }
        
        .transactions-table {
            width: 100%;
            border-collapse: collapse;
            margin-bottom: 20px;
        }
        
        .transactions-table thead {
            background: #f8f9fa;
            border-bottom: 2px solid {{branding.primaryColor}};
        }
        
        .transactions-table th {
            padding: 12px;
            text-align: left;
            font-weight: 600;
            text-transform: uppercase;
            font-size: 11px;
            letter-spacing: 0.5px;
            color: #666;
        }
        
        .transactions-table th.text-right,
        .transactions-table td.text-right {
            text-align: right;
        }
        
        .transactions-table tbody tr {
            border-bottom: 1px solid #e0e0e0;
        }
        
        .transactions-table tbody tr:hover {
            background: #f8f9fa;
        }
        
        .transactions-table td {
            padding: 12px;
            color: #555;
        }
        
        .transaction-type {
            display: inline-block;
            padding: 4px 8px;
            border-radius: 3px;
            font-size: 10px;
            font-weight: 600;
            text-transform: uppercase;
        }
        
        .transaction-type.charge {
            background: #ffebee;
            color: #c62828;
        }
        
        .transaction-type.payment {
            background: #e8f5e9;
            color: #2e7d32;
        }
        
        .transaction-type.adjustment {
            background: #fff3e0;
            color: #ef6c00;
        }
        
        .amount-debit {
            color: #c62828;
        }
        
        .amount-credit {
            color: #2e7d32;
        }
        
        .aging-section {
            background: #f8f9fa;
            padding: 20px;
            border-radius: 10px;
            margin-bottom: 30px;
        }
        
        .aging-section h3 {
            font-size: 16px;
            color: {{branding.primaryColor}};
            margin-bottom: 15px;
        }
        
        .aging-grid {
            display: grid;
            grid-template-columns: repeat(5, 1fr);
            gap: 15px;
        }
        
        .aging-item {
            background: white;
            padding: 15px;
            border-radius: 5px;
            text-align: center;
            border-left: 4px solid;
        }
        
        .aging-item.current {
            border-color: #4caf50;
        }
        
        .aging-item.days-30 {
            border-color: #ffa500;
        }
        
        .aging-item.days-60 {
            border-color: #ff9800;
        }
        
        .aging-item.days-90 {
            border-color: #ff5722;
        }
        
        .aging-item.days-over {
            border-color: #f44336;
        }
        
        .aging-label {
            font-size: 11px;
            color: #666;
            margin-bottom: 5px;
        }
        
        .aging-amount {
            font-size: 18px;
            font-weight: bold;
            color: #333;
        }
        
        .payment-info {
            background: #e3f2fd;
            border-left: 4px solid #2196f3;
            padding: 20px;
            border-radius: 5px;
            margin-bottom: 30px;
        }
        
        .payment-info h4 {
            color: #1565c0;
            margin-bottom: 10px;
            font-size: 14px;
        }
        
        .payment-info p {
            color: #555;
            line-height: 1.8;
            margin: 5px 0;
        }
        
        .footer {
            text-align: center;
            padding-top: 30px;
            border-top: 2px solid #e0e0e0;
            color: #888;
            font-size: 11px;
        }
        
        @media print {
            body {
                padding: 20px;
            }
            
            .transactions-table tbody tr:hover {
                background: none;
            }
        }
    </style>
</head>
<body>
    <div class="header">
        <div class="company-info">
            {{#if branding.logoUrl}}
            <div class="company-logo">
                <img src="{{branding.logoUrl}}" alt="{{branding.companyName}}">
            </div>
            {{/if}}
            <div class="company-name">{{branding.companyName}}</div>
            <div class="company-details">
                {{#if branding.address}}{{branding.address}}<br>{{/if}}
                {{#if branding.city}}{{branding.city}}, {{/if}}{{#if branding.state}}{{branding.state}} {{/if}}{{#if branding.zipCode}}{{branding.zipCode}}{{/if}}<br>
                {{#if branding.phone}}Phone: {{branding.phone}}<br>{{/if}}
                {{#if branding.email}}Email: {{branding.email}}{{/if}}
            </div>
        </div>
        
        <div class="statement-title">
            <h1>STATEMENT</h1>
            <div class="period">{{data.statementPeriod}}</div>
        </div>
    </div>
    
    <div class="account-summary">
        <h2>Account Summary</h2>
        <div class="summary-grid">
            <div class="summary-item">
                <div class="summary-label">Previous Balance</div>
                <div class="summary-value">{{formatCurrency data.previousBalance}}</div>
            </div>
            <div class="summary-item">
                <div class="summary-label">Total Charges</div>
                <div class="summary-value">{{formatCurrency data.totalCharges}}</div>
            </div>
            <div class="summary-item">
                <div class="summary-label">Total Payments</div>
                <div class="summary-value">{{formatCurrency data.totalPayments}}</div>
            </div>
            <div class="summary-item">
                <div class="summary-label">Current Balance</div>
                <div class="summary-value">{{formatCurrency data.currentBalance}}</div>
            </div>
            <div class="summary-item">
                <div class="summary-label">Amount Due</div>
                <div class="summary-value">{{formatCurrency data.amountDue}}</div>
            </div>
            <div class="summary-item">
                <div class="summary-label">Due Date</div>
                <div class="summary-value" style="font-size: 16px;">{{formatDate data.dueDate "DD MMM YYYY"}}</div>
            </div>
        </div>
    </div>
    
    <div class="account-info">
        <div class="info-section">
            <h3>Account Holder</h3>
            <address>
                <strong>{{data.accountHolder.name}}</strong><br>
                {{#if data.accountHolder.accountNumber}}Account #: {{data.accountHolder.accountNumber}}<br>{{/if}}
                {{#if data.accountHolder.address}}{{data.accountHolder.address}}<br>{{/if}}
                {{#if data.accountHolder.city}}{{data.accountHolder.city}}, {{/if}}{{#if data.accountHolder.state}}{{data.accountHolder.state}} {{/if}}{{#if data.accountHolder.zipCode}}{{data.accountHolder.zipCode}}{{/if}}<br>
                {{#if data.accountHolder.email}}{{data.accountHolder.email}}<br>{{/if}}
                {{#if data.accountHolder.phone}}{{data.accountHolder.phone}}{{/if}}
            </address>
        </div>
        
        {{#if data.property}}
        <div class="info-section">
            <h3>Property</h3>
            <address>
                <strong>{{data.property.address}}</strong><br>
                {{#if data.property.unit}}Unit: {{data.property.unit}}<br>{{/if}}
                {{data.property.city}}, {{data.property.state}} {{data.property.zipCode}}
            </address>
        </div>
        {{/if}}
    </div>
    
    {{#if data.agingReport}}
    <div class="aging-section">
        <h3>Account Aging</h3>
        <div class="aging-grid">
            <div class="aging-item current">
                <div class="aging-label">Current</div>
                <div class="aging-amount">{{formatCurrency data.agingReport.current}}</div>
            </div>
            <div class="aging-item days-30">
                <div class="aging-label">1-30 Days</div>
                <div class="aging-amount">{{formatCurrency data.agingReport.days30}}</div>
            </div>
            <div class="aging-item days-60">
                <div class="aging-label">31-60 Days</div>
                <div class="aging-amount">{{formatCurrency data.agingReport.days60}}</div>
            </div>
            <div class="aging-item days-90">
                <div class="aging-label">61-90 Days</div>
                <div class="aging-amount">{{formatCurrency data.agingReport.days90}}</div>
            </div>
            <div class="aging-item days-over">
                <div class="aging-label">Over 90 Days</div>
                <div class="aging-amount">{{formatCurrency data.agingReport.over90}}</div>
            </div>
        </div>
    </div>
    {{/if}}
    
    <div class="transactions-section">
        <h2 class="section-title">Transaction History</h2>
        <table class="transactions-table">
            <thead>
                <tr>
                    <th>Date</th>
                    <th>Type</th>
                    <th>Description</th>
                    <th>Reference</th>
                    <th class="text-right">Charges</th>
                    <th class="text-right">Payments</th>
                    <th class="text-right">Balance</th>
                </tr>
            </thead>
            <tbody>
                {{#each data.transactions}}
                <tr>
                    <td>{{formatDate this.date "DD MMM YYYY"}}</td>
                    <td>
                        <span class="transaction-type {{lowerCase this.type}}">{{this.type}}</span>
                    </td>
                    <td>{{this.description}}</td>
                    <td>{{this.reference}}</td>
                    <td class="text-right amount-debit">
                        {{#if (eq this.type "CHARGE")}}
                        {{formatCurrency this.amount}}
                        {{/if}}
                    </td>
                    <td class="text-right amount-credit">
                        {{#if (eq this.type "PAYMENT")}}
                        {{formatCurrency this.amount}}
                        {{/if}}
                    </td>
                    <td class="text-right">{{formatCurrency this.balance}}</td>
                </tr>
                {{/each}}
            </tbody>
        </table>
    </div>
    
    {{#if data.paymentInstructions}}
    <div class="payment-info">
        <h4>Payment Instructions</h4>
        {{#each data.paymentInstructions}}
        <p>{{this}}</p>
        {{/each}}
    </div>
    {{/if}}
    
    {{#if data.notes}}
    <div class="payment-info" style="background: #fff3e0; border-color: #ff9800;">
        <h4 style="color: #e65100;">Important Notes</h4>
        <p>{{data.notes}}</p>
    </div>
    {{/if}}
    
    <div class="footer">
        {{#if branding.footerText}}
        <p>{{branding.footerText}}</p>
        {{/if}}
        <p>{{branding.companyName}} | {{branding.phone}} | {{branding.email}}</p>
        {{#if branding.website}}
        <p>{{branding.website}}</p>
        {{/if}}
    <p style="margin-top: 10px;">Please remit payment by {{formatDate data.dueDate "DD MMM YYYY"}} to avoid late fees.</p>
    </div>
</body>
</html>$tpl_statement$,
    '',
    1,
    false, true, true,
    CURRENT_TIMESTAMP, CURRENT_TIMESTAMP,
    '00000000-0000-0000-0000-000000000001'
) ON CONFLICT (id) DO NOTHING;

-- Version for statement template
INSERT INTO documents_management.template_versions (
    id, template_id, version_number,
    html_template, css_content, changelog,
    status, published_at, created_at, created_by
) VALUES (
    gen_random_uuid(),
    'b2c3d4e5-f6a7-4b5c-9d0e-1f2a3b4c5d6e',
    1,
    $tpl_statement$<!DOCTYPE html>
<html lang="{{metadata.language}}">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Statement - {{data.statementPeriod}}</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        
        body {
            font-family: 'Helvetica Neue', Arial, sans-serif;
            font-size: 12px;
            line-height: 1.6;
            color: #333;
            padding: 40px;
        }
        
        .header {
            display: flex;
            justify-content: space-between;
            align-items: flex-start;
            margin-bottom: 40px;
            padding-bottom: 20px;
            border-bottom: 2px solid {{branding.primaryColor}};
        }
        
        .company-info {
            flex: 1;
        }
        
        .company-logo img {
            max-height: 80px;
            max-width: 200px;
        }
        
        .company-name {
            font-size: 24px;
            font-weight: bold;
            color: {{branding.primaryColor}};
            margin-bottom: 10px;
        }
        
        .company-details {
            color: #666;
            line-height: 1.8;
        }
        
        .statement-title {
            text-align: right;
            flex: 1;
        }
        
        .statement-title h1 {
            font-size: 36px;
            color: {{branding.primaryColor}};
            margin-bottom: 5px;
        }
        
        .statement-title .period {
            font-size: 14px;
            color: #666;
        }
        
        .account-summary {
            background: linear-gradient(135deg, {{branding.primaryColor}} 0%, {{branding.secondaryColor}} 100%);
            color: white;
            padding: 30px;
            border-radius: 10px;
            margin-bottom: 30px;
        }
        
        .account-summary h2 {
            font-size: 18px;
            margin-bottom: 20px;
        }
        
        .summary-grid {
            display: grid;
            grid-template-columns: repeat(3, 1fr);
            gap: 20px;
        }
        
        .summary-item {
            background: rgba(255, 255, 255, 0.1);
            padding: 15px;
            border-radius: 5px;
        }
        
        .summary-label {
            font-size: 11px;
            opacity: 0.8;
            margin-bottom: 5px;
            text-transform: uppercase;
            letter-spacing: 1px;
        }
        
        .summary-value {
            font-size: 24px;
            font-weight: bold;
        }
        
        .account-info {
            display: grid;
            grid-template-columns: 1fr 1fr;
            gap: 30px;
            margin-bottom: 30px;
        }
        
        .info-section h3 {
            font-size: 14px;
            color: {{branding.primaryColor}};
            margin-bottom: 10px;
            text-transform: uppercase;
            letter-spacing: 1px;
        }
        
        .info-section address {
            font-style: normal;
            line-height: 1.8;
            color: #666;
        }
        
        .transactions-section {
            margin-bottom: 30px;
        }
        
        .section-title {
            font-size: 18px;
            color: {{branding.primaryColor}};
            margin-bottom: 15px;
            padding-bottom: 10px;
            border-bottom: 2px solid #e0e0e0;
        }
        
        .transactions-table {
            width: 100%;
            border-collapse: collapse;
            margin-bottom: 20px;
        }
        
        .transactions-table thead {
            background: #f8f9fa;
            border-bottom: 2px solid {{branding.primaryColor}};
        }
        
        .transactions-table th {
            padding: 12px;
            text-align: left;
            font-weight: 600;
            text-transform: uppercase;
            font-size: 11px;
            letter-spacing: 0.5px;
            color: #666;
        }
        
        .transactions-table th.text-right,
        .transactions-table td.text-right {
            text-align: right;
        }
        
        .transactions-table tbody tr {
            border-bottom: 1px solid #e0e0e0;
        }
        
        .transactions-table tbody tr:hover {
            background: #f8f9fa;
        }
        
        .transactions-table td {
            padding: 12px;
            color: #555;
        }
        
        .transaction-type {
            display: inline-block;
            padding: 4px 8px;
            border-radius: 3px;
            font-size: 10px;
            font-weight: 600;
            text-transform: uppercase;
        }
        
        .transaction-type.charge {
            background: #ffebee;
            color: #c62828;
        }
        
        .transaction-type.payment {
            background: #e8f5e9;
            color: #2e7d32;
        }
        
        .transaction-type.adjustment {
            background: #fff3e0;
            color: #ef6c00;
        }
        
        .amount-debit {
            color: #c62828;
        }
        
        .amount-credit {
            color: #2e7d32;
        }
        
        .aging-section {
            background: #f8f9fa;
            padding: 20px;
            border-radius: 10px;
            margin-bottom: 30px;
        }
        
        .aging-section h3 {
            font-size: 16px;
            color: {{branding.primaryColor}};
            margin-bottom: 15px;
        }
        
        .aging-grid {
            display: grid;
            grid-template-columns: repeat(5, 1fr);
            gap: 15px;
        }
        
        .aging-item {
            background: white;
            padding: 15px;
            border-radius: 5px;
            text-align: center;
            border-left: 4px solid;
        }
        
        .aging-item.current {
            border-color: #4caf50;
        }
        
        .aging-item.days-30 {
            border-color: #ffa500;
        }
        
        .aging-item.days-60 {
            border-color: #ff9800;
        }
        
        .aging-item.days-90 {
            border-color: #ff5722;
        }
        
        .aging-item.days-over {
            border-color: #f44336;
        }
        
        .aging-label {
            font-size: 11px;
            color: #666;
            margin-bottom: 5px;
        }
        
        .aging-amount {
            font-size: 18px;
            font-weight: bold;
            color: #333;
        }
        
        .payment-info {
            background: #e3f2fd;
            border-left: 4px solid #2196f3;
            padding: 20px;
            border-radius: 5px;
            margin-bottom: 30px;
        }
        
        .payment-info h4 {
            color: #1565c0;
            margin-bottom: 10px;
            font-size: 14px;
        }
        
        .payment-info p {
            color: #555;
            line-height: 1.8;
            margin: 5px 0;
        }
        
        .footer {
            text-align: center;
            padding-top: 30px;
            border-top: 2px solid #e0e0e0;
            color: #888;
            font-size: 11px;
        }
        
        @media print {
            body {
                padding: 20px;
            }
            
            .transactions-table tbody tr:hover {
                background: none;
            }
        }
    </style>
</head>
<body>
    <div class="header">
        <div class="company-info">
            {{#if branding.logoUrl}}
            <div class="company-logo">
                <img src="{{branding.logoUrl}}" alt="{{branding.companyName}}">
            </div>
            {{/if}}
            <div class="company-name">{{branding.companyName}}</div>
            <div class="company-details">
                {{#if branding.address}}{{branding.address}}<br>{{/if}}
                {{#if branding.city}}{{branding.city}}, {{/if}}{{#if branding.state}}{{branding.state}} {{/if}}{{#if branding.zipCode}}{{branding.zipCode}}{{/if}}<br>
                {{#if branding.phone}}Phone: {{branding.phone}}<br>{{/if}}
                {{#if branding.email}}Email: {{branding.email}}{{/if}}
            </div>
        </div>
        
        <div class="statement-title">
            <h1>STATEMENT</h1>
            <div class="period">{{data.statementPeriod}}</div>
        </div>
    </div>
    
    <div class="account-summary">
        <h2>Account Summary</h2>
        <div class="summary-grid">
            <div class="summary-item">
                <div class="summary-label">Previous Balance</div>
                <div class="summary-value">{{formatCurrency data.previousBalance}}</div>
            </div>
            <div class="summary-item">
                <div class="summary-label">Total Charges</div>
                <div class="summary-value">{{formatCurrency data.totalCharges}}</div>
            </div>
            <div class="summary-item">
                <div class="summary-label">Total Payments</div>
                <div class="summary-value">{{formatCurrency data.totalPayments}}</div>
            </div>
            <div class="summary-item">
                <div class="summary-label">Current Balance</div>
                <div class="summary-value">{{formatCurrency data.currentBalance}}</div>
            </div>
            <div class="summary-item">
                <div class="summary-label">Amount Due</div>
                <div class="summary-value">{{formatCurrency data.amountDue}}</div>
            </div>
            <div class="summary-item">
                <div class="summary-label">Due Date</div>
                <div class="summary-value" style="font-size: 16px;">{{formatDate data.dueDate "DD MMM YYYY"}}</div>
            </div>
        </div>
    </div>
    
    <div class="account-info">
        <div class="info-section">
            <h3>Account Holder</h3>
            <address>
                <strong>{{data.accountHolder.name}}</strong><br>
                {{#if data.accountHolder.accountNumber}}Account #: {{data.accountHolder.accountNumber}}<br>{{/if}}
                {{#if data.accountHolder.address}}{{data.accountHolder.address}}<br>{{/if}}
                {{#if data.accountHolder.city}}{{data.accountHolder.city}}, {{/if}}{{#if data.accountHolder.state}}{{data.accountHolder.state}} {{/if}}{{#if data.accountHolder.zipCode}}{{data.accountHolder.zipCode}}{{/if}}<br>
                {{#if data.accountHolder.email}}{{data.accountHolder.email}}<br>{{/if}}
                {{#if data.accountHolder.phone}}{{data.accountHolder.phone}}{{/if}}
            </address>
        </div>
        
        {{#if data.property}}
        <div class="info-section">
            <h3>Property</h3>
            <address>
                <strong>{{data.property.address}}</strong><br>
                {{#if data.property.unit}}Unit: {{data.property.unit}}<br>{{/if}}
                {{data.property.city}}, {{data.property.state}} {{data.property.zipCode}}
            </address>
        </div>
        {{/if}}
    </div>
    
    {{#if data.agingReport}}
    <div class="aging-section">
        <h3>Account Aging</h3>
        <div class="aging-grid">
            <div class="aging-item current">
                <div class="aging-label">Current</div>
                <div class="aging-amount">{{formatCurrency data.agingReport.current}}</div>
            </div>
            <div class="aging-item days-30">
                <div class="aging-label">1-30 Days</div>
                <div class="aging-amount">{{formatCurrency data.agingReport.days30}}</div>
            </div>
            <div class="aging-item days-60">
                <div class="aging-label">31-60 Days</div>
                <div class="aging-amount">{{formatCurrency data.agingReport.days60}}</div>
            </div>
            <div class="aging-item days-90">
                <div class="aging-label">61-90 Days</div>
                <div class="aging-amount">{{formatCurrency data.agingReport.days90}}</div>
            </div>
            <div class="aging-item days-over">
                <div class="aging-label">Over 90 Days</div>
                <div class="aging-amount">{{formatCurrency data.agingReport.over90}}</div>
            </div>
        </div>
    </div>
    {{/if}}
    
    <div class="transactions-section">
        <h2 class="section-title">Transaction History</h2>
        <table class="transactions-table">
            <thead>
                <tr>
                    <th>Date</th>
                    <th>Type</th>
                    <th>Description</th>
                    <th>Reference</th>
                    <th class="text-right">Charges</th>
                    <th class="text-right">Payments</th>
                    <th class="text-right">Balance</th>
                </tr>
            </thead>
            <tbody>
                {{#each data.transactions}}
                <tr>
                    <td>{{formatDate this.date "DD MMM YYYY"}}</td>
                    <td>
                        <span class="transaction-type {{lowerCase this.type}}">{{this.type}}</span>
                    </td>
                    <td>{{this.description}}</td>
                    <td>{{this.reference}}</td>
                    <td class="text-right amount-debit">
                        {{#if (eq this.type "CHARGE")}}
                        {{formatCurrency this.amount}}
                        {{/if}}
                    </td>
                    <td class="text-right amount-credit">
                        {{#if (eq this.type "PAYMENT")}}
                        {{formatCurrency this.amount}}
                        {{/if}}
                    </td>
                    <td class="text-right">{{formatCurrency this.balance}}</td>
                </tr>
                {{/each}}
            </tbody>
        </table>
    </div>
    
    {{#if data.paymentInstructions}}
    <div class="payment-info">
        <h4>Payment Instructions</h4>
        {{#each data.paymentInstructions}}
        <p>{{this}}</p>
        {{/each}}
    </div>
    {{/if}}
    
    {{#if data.notes}}
    <div class="payment-info" style="background: #fff3e0; border-color: #ff9800;">
        <h4 style="color: #e65100;">Important Notes</h4>
        <p>{{data.notes}}</p>
    </div>
    {{/if}}
    
    <div class="footer">
        {{#if branding.footerText}}
        <p>{{branding.footerText}}</p>
        {{/if}}
        <p>{{branding.companyName}} | {{branding.phone}} | {{branding.email}}</p>
        {{#if branding.website}}
        <p>{{branding.website}}</p>
        {{/if}}
    <p style="margin-top: 10px;">Please remit payment by {{formatDate data.dueDate "DD MMM YYYY"}} to avoid late fees.</p>
    </div>
</body>
</html>$tpl_statement$,
    '',
    'Initial template version seeded from database migration',
    'published',
    CURRENT_TIMESTAMP, CURRENT_TIMESTAMP,
    '00000000-0000-0000-0000-000000000001'
) ON CONFLICT (template_id, version_number) DO NOTHING;

-- Template: Default Lease Agreement Template (lease)
INSERT INTO documents_management.templates (
    id, tenant_id, name, document_type, description,
    html_template, css_content, version_number,
    is_default, is_active, is_system_template,
    created_at, updated_at, created_by
) VALUES (
    'a1b2c3d4-e5f6-4a5b-8c9d-0e1f2a3b4c5d',
    '00000000-0000-0000-0000-000000000001',
    'Default Lease Agreement Template',
    'lease',
    'System default residential lease agreement template',
    $tpl_lease$<!DOCTYPE html>
<html lang="{{metadata.language}}">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Lease Agreement - {{data.property.address}}</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        
        body {
            font-family: Georgia, 'Times New Roman', serif;
            font-size: 11px;
            line-height: 1.8;
            color: #333;
            padding: 40px;
            max-width: 850px;
            margin: 0 auto;
        }
        
        .header {
            text-align: center;
            margin-bottom: 40px;
            padding-bottom: 20px;
            border-bottom: 3px double {{branding.primaryColor}};
        }
        
        .company-logo {
            margin-bottom: 20px;
        }
        
        .company-logo img {
            max-height: 60px;
        }
        
        .document-title {
            font-size: 28px;
            font-weight: bold;
            color: {{branding.primaryColor}};
            margin-bottom: 10px;
            text-transform: uppercase;
            letter-spacing: 2px;
        }
        
        .document-subtitle {
            font-size: 14px;
            color: #666;
        }
        
        .parties-section {
            background: #f8f9fa;
            padding: 25px;
            border-radius: 5px;
            margin-bottom: 30px;
            border-left: 4px solid {{branding.primaryColor}};
        }
        
        .party {
            margin-bottom: 20px;
        }
        
        .party:last-child {
            margin-bottom: 0;
        }
        
        .party-label {
            font-weight: bold;
            color: {{branding.primaryColor}};
            text-transform: uppercase;
            font-size: 12px;
            letter-spacing: 1px;
            margin-bottom: 8px;
        }
        
        .party-info {
            line-height: 2;
            color: #555;
        }
        
        .property-section {
            background: #e8f5e9;
            padding: 25px;
            border-radius: 5px;
            margin-bottom: 30px;
            border-left: 4px solid #4caf50;
        }
        
        .property-section h2 {
            font-size: 16px;
            color: #2e7d32;
            margin-bottom: 15px;
            text-transform: uppercase;
        }
        
        .property-details {
            line-height: 2;
        }
        
        .section {
            margin-bottom: 30px;
            page-break-inside: avoid;
        }
        
        .section-number {
            display: inline-block;
            width: 40px;
            height: 40px;
            background: {{branding.primaryColor}};
            color: white;
            border-radius: 50%;
            text-align: center;
            line-height: 40px;
            font-weight: bold;
            float: left;
            margin-right: 15px;
        }
        
        .section-title {
            font-size: 16px;
            font-weight: bold;
            color: {{branding.primaryColor}};
            margin-bottom: 15px;
            padding-top: 5px;
        }
        
        .section-content {
            clear: both;
            padding-left: 55px;
            text-align: justify;
        }
        
        .subsection {
            margin: 15px 0;
        }
        
        .subsection-title {
            font-weight: bold;
            margin-bottom: 8px;
            color: #555;
        }
        
        .terms-list {
            list-style: none;
            padding-left: 0;
        }
        
        .terms-list li {
            padding: 8px 0;
            padding-left: 25px;
            position: relative;
        }
        
        .terms-list li:before {
            content: "▸";
            position: absolute;
            left: 0;
            color: {{branding.primaryColor}};
            font-weight: bold;
        }
        
        .financial-table {
            width: 100%;
            border-collapse: collapse;
            margin: 20px 0;
            background: white;
        }
        
        .financial-table th {
            background: {{branding.primaryColor}};
            color: white;
            padding: 12px;
            text-align: left;
            font-weight: 600;
        }
        
        .financial-table td {
            padding: 12px;
            border-bottom: 1px solid #e0e0e0;
        }
        
        .financial-table tr:hover {
            background: #f8f9fa;
        }
        
        .highlight-box {
            background: #fff3e0;
            border-left: 4px solid #ff9800;
            padding: 20px;
            margin: 20px 0;
            border-radius: 5px;
        }
        
        .highlight-box h4 {
            color: #e65100;
            margin-bottom: 10px;
            font-size: 13px;
            text-transform: uppercase;
        }
        
        .signatures-section {
            margin-top: 50px;
            page-break-inside: avoid;
        }
        
        .signatures-title {
            font-size: 18px;
            color: {{branding.primaryColor}};
            margin-bottom: 30px;
            text-align: center;
            text-transform: uppercase;
            letter-spacing: 2px;
        }
        
        .signature-blocks {
            display: grid;
            grid-template-columns: 1fr 1fr;
            gap: 40px;
            margin-top: 40px;
        }
        
        .signature-block {
            padding: 20px;
            border: 2px solid #e0e0e0;
            border-radius: 5px;
        }
        
        .signature-line {
            border-top: 2px solid #333;
            margin: 40px 0 10px 0;
            padding-top: 10px;
        }
        
        .signature-label {
            font-weight: bold;
            color: {{branding.primaryColor}};
            margin-bottom: 5px;
        }
        
        .signature-date {
            margin-top: 20px;
            padding-top: 10px;
            border-top: 1px solid #e0e0e0;
        }
        
        .footer {
            margin-top: 50px;
            padding-top: 20px;
            border-top: 2px solid #e0e0e0;
            text-align: center;
            color: #888;
            font-size: 10px;
        }
        
        @media print {
            body {
                padding: 20px;
            }
            
            .section {
                page-break-inside: avoid;
            }
            
            .signatures-section {
                page-break-before: always;
            }
        }
    </style>
</head>
<body>
    <div class="header">
        {{#if branding.logoUrl}}
        <div class="company-logo">
            <img src="{{branding.logoUrl}}" alt="{{branding.companyName}}">
        </div>
        {{/if}}
        <h1 class="document-title">Residential Lease Agreement</h1>
        <div class="document-subtitle">Lease Number: {{data.leaseNumber}}</div>
    </div>
    
    <div class="parties-section">
        <div class="party">
            <div class="party-label">Landlord (Lessor)</div>
            <div class="party-info">
                <strong>{{branding.companyName}}</strong><br>
                {{branding.address}}, {{branding.city}}, {{branding.state}} {{branding.zipCode}}<br>
                Phone: {{branding.phone}} | Email: {{branding.email}}
            </div>
        </div>
        
        <div class="party">
            <div class="party-label">Tenant (Lessee)</div>
            <div class="party-info">
                <strong>{{data.tenant.name}}</strong><br>
                {{#if data.tenant.email}}Email: {{data.tenant.email}}<br>{{/if}}
                {{#if data.tenant.phone}}Phone: {{data.tenant.phone}}{{/if}}
            </div>
        </div>
    </div>
    
    <div class="property-section">
        <h2>Leased Premises</h2>
        <div class="property-details">
            <strong>Property Address:</strong> {{data.property.address}}<br>
            {{#if data.property.unit}}<strong>Unit:</strong> {{data.property.unit}}<br>{{/if}}
            <strong>City:</strong> {{data.property.city}}, <strong>State:</strong> {{data.property.state}}, <strong>ZIP:</strong> {{data.property.zipCode}}<br>
            {{#if data.property.type}}<strong>Property Type:</strong> {{data.property.type}}<br>{{/if}}
            {{#if data.property.bedrooms}}<strong>Bedrooms:</strong> {{data.property.bedrooms}} | {{/if}}
            {{#if data.property.bathrooms}}<strong>Bathrooms:</strong> {{data.property.bathrooms}}{{/if}}
        </div>
    </div>
    
    <div class="section">
        <div class="section-number">1</div>
        <h2 class="section-title">Lease Term</h2>
        <div class="section-content">
            <p>This Lease Agreement ("Agreement") is entered into on <strong>{{formatDate data.leaseStartDate "DD MMM YYYY"}}</strong> and shall commence on <strong>{{formatDate data.leaseStartDate "DD MMM YYYY"}}</strong> and continue until <strong>{{formatDate data.leaseEndDate "DD MMM YYYY"}}</strong>, at which time this Agreement shall terminate unless renewed or extended in writing by both parties.</p>
            
            <div class="subsection">
                <div class="subsection-title">Lease Duration:</div>
                <p>{{data.leaseDuration}} (from {{formatDate data.leaseStartDate "DD MMM YYYY"}} to {{formatDate data.leaseEndDate "DD MMM YYYY"}})</p>
            </div>
        </div>
    </div>
    
    <div class="section">
        <div class="section-number">2</div>
        <h2 class="section-title">Rent and Payment Terms</h2>
        <div class="section-content">
            <table class="financial-table">
                <tr>
                    <th>Item</th>
                    <th style="text-align: right;">Amount</th>
                </tr>
                <tr>
                    <td><strong>Monthly Rent</strong></td>
                    <td style="text-align: right;"><strong>{{formatCurrency data.monthlyRent data.currency}}</strong></td>
                </tr>
                {{#if data.securityDeposit}}
                <tr>
                    <td>Security Deposit</td>
                    <td style="text-align: right;">{{formatCurrency data.securityDeposit data.currency}}</td>
                </tr>
                {{/if}}
                {{#if data.petDeposit}}
                <tr>
                    <td>Pet Deposit</td>
                    <td style="text-align: right;">{{formatCurrency data.petDeposit data.currency}}</td>
                </tr>
                {{/if}}
                {{#if data.moveInFee}}
                <tr>
                    <td>Move-in Fee</td>
                    <td style="text-align: right;">{{formatCurrency data.moveInFee data.currency}}</td>
                </tr>
                {{/if}}
            </table>
            
            <div class="subsection">
                <div class="subsection-title">Payment Schedule:</div>
                <ul class="terms-list">
                    <li>Rent is due on the <strong>{{data.rentDueDay}}</strong> day of each month</li>
                    <li>Payment must be received by the due date to avoid late fees</li>
                    {{#if data.lateFee}}
                    <li>Late Fee: <strong>{{formatCurrency data.lateFee data.currency}}</strong> if payment is received after <strong>{{data.gracePeriod}}</strong> days</li>
                    {{/if}}
                    {{#if data.paymentMethods}}
                    <li>Accepted Payment Methods: {{join data.paymentMethods ", "}}</li>
                    {{/if}}
                </ul>
            </div>
        </div>
    </div>
    
    <div class="section">
        <div class="section-number">3</div>
        <h2 class="section-title">Security Deposit</h2>
        <div class="section-content">
            <p>Tenant has deposited <strong>{{formatCurrency data.securityDeposit data.currency}}</strong> with Landlord as security for the performance of Tenant's obligations under this Agreement. The security deposit will be returned to Tenant within the time period required by state law after the termination of this Agreement, less any deductions for damages, unpaid rent, or other obligations.</p>
        </div>
    </div>
    
    <div class="section">
        <div class="section-number">4</div>
        <h2 class="section-title">Use of Premises</h2>
        <div class="section-content">
            <p>The premises shall be used and occupied by Tenant exclusively as a private residential dwelling. No part of the premises shall be used for any business, profession, or trade of any kind.</p>
            
            {{#if data.occupants}}
            <div class="subsection">
                <div class="subsection-title">Authorized Occupants:</div>
                <ul class="terms-list">
                    {{#each data.occupants}}
                    <li>{{this}}</li>
                    {{/each}}
                </ul>
            </div>
            {{/if}}
        </div>
    </div>
    
    <div class="section">
        <div class="section-number">5</div>
        <h2 class="section-title">Utilities and Services</h2>
        <div class="section-content">
            {{#if data.utilitiesIncluded}}
            <div class="subsection">
                <div class="subsection-title">Utilities Included in Rent:</div>
                <ul class="terms-list">
                    {{#each data.utilitiesIncluded}}
                    <li>{{this}}</li>
                    {{/each}}
                </ul>
            </div>
            {{/if}}
            
            {{#if data.utilitiesTenantResponsible}}
            <div class="subsection">
                <div class="subsection-title">Utilities Tenant is Responsible For:</div>
                <ul class="terms-list">
                    {{#each data.utilitiesTenantResponsible}}
                    <li>{{this}}</li>
                    {{/each}}
                </ul>
            </div>
            {{/if}}
        </div>
    </div>
    
    <div class="section">
        <div class="section-number">6</div>
        <h2 class="section-title">Maintenance and Repairs</h2>
        <div class="section-content">
            <p>Landlord shall maintain the premises in habitable condition and make necessary repairs to keep the premises in good working order. Tenant shall notify Landlord promptly of any needed repairs and shall maintain the premises in a clean and sanitary condition.</p>
            
            <div class="highlight-box">
                <h4>Tenant Responsibilities</h4>
                <ul class="terms-list">
                    <li>Keep the premises clean and sanitary</li>
                    <li>Dispose of all rubbish and garbage in a clean and sanitary manner</li>
                    <li>Use all utilities and appliances in a reasonable manner</li>
                    <li>Report any needed repairs or maintenance promptly to Landlord</li>
                    <li>Reimburse Landlord for repairs caused by Tenant's negligence or misuse</li>
                </ul>
            </div>
        </div>
    </div>
    
    <div class="section">
        <div class="section-number">7</div>
        <h2 class="section-title">Pets</h2>
        <div class="section-content">
            {{#if data.petsAllowed}}
            <p>Tenant is permitted to keep the following pet(s) on the premises:</p>
            {{#if data.pets}}
            <ul class="terms-list">
                {{#each data.pets}}
                <li>{{this.type}} - {{this.breed}} - {{this.name}} (Weight: {{this.weight}} lbs)</li>
                {{/each}}
            </ul>
            {{/if}}
            {{#if data.petDeposit}}
            <p>A pet deposit of <strong>{{formatCurrency data.petDeposit data.currency}}</strong> has been paid.</p>
            {{/if}}
            {{#if data.petRent}}
            <p>Monthly pet rent: <strong>{{formatCurrency data.petRent data.currency}}</strong></p>
            {{/if}}
            {{else}}
            <p><strong>No pets are allowed</strong> on the premises without prior written consent from Landlord.</p>
            {{/if}}
        </div>
    </div>
    
    <div class="section">
        <div class="section-number">8</div>
        <h2 class="section-title">Termination and Renewal</h2>
        <div class="section-content">
            <p>Either party may terminate this Agreement by providing written notice at least <strong>{{data.noticeRequired}}</strong> days prior to the desired termination date. Upon termination, Tenant shall vacate the premises and return all keys and access devices to Landlord.</p>
            
            {{#if data.renewalTerms}}
            <div class="subsection">
                <div class="subsection-title">Renewal Terms:</div>
                <p>{{data.renewalTerms}}</p>
            </div>
            {{/if}}
        </div>
    </div>
    
    {{#if data.additionalTerms}}
    <div class="section">
        <div class="section-number">9</div>
        <h2 class="section-title">Additional Terms and Conditions</h2>
        <div class="section-content">
            <ul class="terms-list">
                {{#each data.additionalTerms}}
                <li>{{this}}</li>
                {{/each}}
            </ul>
        </div>
    </div>
    {{/if}}
    
    <div class="signatures-section">
        <h2 class="signatures-title">Signatures</h2>
        <p style="text-align: center; margin-bottom: 30px;">By signing below, both parties acknowledge that they have read, understood, and agree to be bound by all terms and conditions of this Lease Agreement.</p>
        
        <div class="signature-blocks">
            <div class="signature-block">
                <div class="signature-label">LANDLORD</div>
                <div class="signature-line">
                    <strong>{{branding.companyName}}</strong>
                </div>
                <div class="signature-date">
                    Date: _______________________
                </div>
            </div>
            
            <div class="signature-block">
                <div class="signature-label">TENANT</div>
                <div class="signature-line">
                    <strong>{{data.tenant.name}}</strong>
                </div>
                <div class="signature-date">
                    Date: _______________________
                </div>
            </div>
        </div>
    </div>
    
    <div class="footer">
        <p>{{branding.companyName}} | {{branding.phone}} | {{branding.email}}</p>
        {{#if branding.website}}
        <p>{{branding.website}}</p>
        {{/if}}
        <p style="margin-top: 10px;">This document is a legally binding agreement. All parties should retain a copy for their records.</p>
    </div>
</body>
</html>$tpl_lease$,
    '',
    1,
    false, true, true,
    CURRENT_TIMESTAMP, CURRENT_TIMESTAMP,
    '00000000-0000-0000-0000-000000000001'
) ON CONFLICT (id) DO NOTHING;

-- Version for lease template
INSERT INTO documents_management.template_versions (
    id, template_id, version_number,
    html_template, css_content, changelog,
    status, published_at, created_at, created_by
) VALUES (
    gen_random_uuid(),
    'a1b2c3d4-e5f6-4a5b-8c9d-0e1f2a3b4c5d',
    1,
    $tpl_lease$<!DOCTYPE html>
<html lang="{{metadata.language}}">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Lease Agreement - {{data.property.address}}</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        
        body {
            font-family: Georgia, 'Times New Roman', serif;
            font-size: 11px;
            line-height: 1.8;
            color: #333;
            padding: 40px;
            max-width: 850px;
            margin: 0 auto;
        }
        
        .header {
            text-align: center;
            margin-bottom: 40px;
            padding-bottom: 20px;
            border-bottom: 3px double {{branding.primaryColor}};
        }
        
        .company-logo {
            margin-bottom: 20px;
        }
        
        .company-logo img {
            max-height: 60px;
        }
        
        .document-title {
            font-size: 28px;
            font-weight: bold;
            color: {{branding.primaryColor}};
            margin-bottom: 10px;
            text-transform: uppercase;
            letter-spacing: 2px;
        }
        
        .document-subtitle {
            font-size: 14px;
            color: #666;
        }
        
        .parties-section {
            background: #f8f9fa;
            padding: 25px;
            border-radius: 5px;
            margin-bottom: 30px;
            border-left: 4px solid {{branding.primaryColor}};
        }
        
        .party {
            margin-bottom: 20px;
        }
        
        .party:last-child {
            margin-bottom: 0;
        }
        
        .party-label {
            font-weight: bold;
            color: {{branding.primaryColor}};
            text-transform: uppercase;
            font-size: 12px;
            letter-spacing: 1px;
            margin-bottom: 8px;
        }
        
        .party-info {
            line-height: 2;
            color: #555;
        }
        
        .property-section {
            background: #e8f5e9;
            padding: 25px;
            border-radius: 5px;
            margin-bottom: 30px;
            border-left: 4px solid #4caf50;
        }
        
        .property-section h2 {
            font-size: 16px;
            color: #2e7d32;
            margin-bottom: 15px;
            text-transform: uppercase;
        }
        
        .property-details {
            line-height: 2;
        }
        
        .section {
            margin-bottom: 30px;
            page-break-inside: avoid;
        }
        
        .section-number {
            display: inline-block;
            width: 40px;
            height: 40px;
            background: {{branding.primaryColor}};
            color: white;
            border-radius: 50%;
            text-align: center;
            line-height: 40px;
            font-weight: bold;
            float: left;
            margin-right: 15px;
        }
        
        .section-title {
            font-size: 16px;
            font-weight: bold;
            color: {{branding.primaryColor}};
            margin-bottom: 15px;
            padding-top: 5px;
        }
        
        .section-content {
            clear: both;
            padding-left: 55px;
            text-align: justify;
        }
        
        .subsection {
            margin: 15px 0;
        }
        
        .subsection-title {
            font-weight: bold;
            margin-bottom: 8px;
            color: #555;
        }
        
        .terms-list {
            list-style: none;
            padding-left: 0;
        }
        
        .terms-list li {
            padding: 8px 0;
            padding-left: 25px;
            position: relative;
        }
        
        .terms-list li:before {
            content: "▸";
            position: absolute;
            left: 0;
            color: {{branding.primaryColor}};
            font-weight: bold;
        }
        
        .financial-table {
            width: 100%;
            border-collapse: collapse;
            margin: 20px 0;
            background: white;
        }
        
        .financial-table th {
            background: {{branding.primaryColor}};
            color: white;
            padding: 12px;
            text-align: left;
            font-weight: 600;
        }
        
        .financial-table td {
            padding: 12px;
            border-bottom: 1px solid #e0e0e0;
        }
        
        .financial-table tr:hover {
            background: #f8f9fa;
        }
        
        .highlight-box {
            background: #fff3e0;
            border-left: 4px solid #ff9800;
            padding: 20px;
            margin: 20px 0;
            border-radius: 5px;
        }
        
        .highlight-box h4 {
            color: #e65100;
            margin-bottom: 10px;
            font-size: 13px;
            text-transform: uppercase;
        }
        
        .signatures-section {
            margin-top: 50px;
            page-break-inside: avoid;
        }
        
        .signatures-title {
            font-size: 18px;
            color: {{branding.primaryColor}};
            margin-bottom: 30px;
            text-align: center;
            text-transform: uppercase;
            letter-spacing: 2px;
        }
        
        .signature-blocks {
            display: grid;
            grid-template-columns: 1fr 1fr;
            gap: 40px;
            margin-top: 40px;
        }
        
        .signature-block {
            padding: 20px;
            border: 2px solid #e0e0e0;
            border-radius: 5px;
        }
        
        .signature-line {
            border-top: 2px solid #333;
            margin: 40px 0 10px 0;
            padding-top: 10px;
        }
        
        .signature-label {
            font-weight: bold;
            color: {{branding.primaryColor}};
            margin-bottom: 5px;
        }
        
        .signature-date {
            margin-top: 20px;
            padding-top: 10px;
            border-top: 1px solid #e0e0e0;
        }
        
        .footer {
            margin-top: 50px;
            padding-top: 20px;
            border-top: 2px solid #e0e0e0;
            text-align: center;
            color: #888;
            font-size: 10px;
        }
        
        @media print {
            body {
                padding: 20px;
            }
            
            .section {
                page-break-inside: avoid;
            }
            
            .signatures-section {
                page-break-before: always;
            }
        }
    </style>
</head>
<body>
    <div class="header">
        {{#if branding.logoUrl}}
        <div class="company-logo">
            <img src="{{branding.logoUrl}}" alt="{{branding.companyName}}">
        </div>
        {{/if}}
        <h1 class="document-title">Residential Lease Agreement</h1>
        <div class="document-subtitle">Lease Number: {{data.leaseNumber}}</div>
    </div>
    
    <div class="parties-section">
        <div class="party">
            <div class="party-label">Landlord (Lessor)</div>
            <div class="party-info">
                <strong>{{branding.companyName}}</strong><br>
                {{branding.address}}, {{branding.city}}, {{branding.state}} {{branding.zipCode}}<br>
                Phone: {{branding.phone}} | Email: {{branding.email}}
            </div>
        </div>
        
        <div class="party">
            <div class="party-label">Tenant (Lessee)</div>
            <div class="party-info">
                <strong>{{data.tenant.name}}</strong><br>
                {{#if data.tenant.email}}Email: {{data.tenant.email}}<br>{{/if}}
                {{#if data.tenant.phone}}Phone: {{data.tenant.phone}}{{/if}}
            </div>
        </div>
    </div>
    
    <div class="property-section">
        <h2>Leased Premises</h2>
        <div class="property-details">
            <strong>Property Address:</strong> {{data.property.address}}<br>
            {{#if data.property.unit}}<strong>Unit:</strong> {{data.property.unit}}<br>{{/if}}
            <strong>City:</strong> {{data.property.city}}, <strong>State:</strong> {{data.property.state}}, <strong>ZIP:</strong> {{data.property.zipCode}}<br>
            {{#if data.property.type}}<strong>Property Type:</strong> {{data.property.type}}<br>{{/if}}
            {{#if data.property.bedrooms}}<strong>Bedrooms:</strong> {{data.property.bedrooms}} | {{/if}}
            {{#if data.property.bathrooms}}<strong>Bathrooms:</strong> {{data.property.bathrooms}}{{/if}}
        </div>
    </div>
    
    <div class="section">
        <div class="section-number">1</div>
        <h2 class="section-title">Lease Term</h2>
        <div class="section-content">
            <p>This Lease Agreement ("Agreement") is entered into on <strong>{{formatDate data.leaseStartDate "DD MMM YYYY"}}</strong> and shall commence on <strong>{{formatDate data.leaseStartDate "DD MMM YYYY"}}</strong> and continue until <strong>{{formatDate data.leaseEndDate "DD MMM YYYY"}}</strong>, at which time this Agreement shall terminate unless renewed or extended in writing by both parties.</p>
            
            <div class="subsection">
                <div class="subsection-title">Lease Duration:</div>
                <p>{{data.leaseDuration}} (from {{formatDate data.leaseStartDate "DD MMM YYYY"}} to {{formatDate data.leaseEndDate "DD MMM YYYY"}})</p>
            </div>
        </div>
    </div>
    
    <div class="section">
        <div class="section-number">2</div>
        <h2 class="section-title">Rent and Payment Terms</h2>
        <div class="section-content">
            <table class="financial-table">
                <tr>
                    <th>Item</th>
                    <th style="text-align: right;">Amount</th>
                </tr>
                <tr>
                    <td><strong>Monthly Rent</strong></td>
                    <td style="text-align: right;"><strong>{{formatCurrency data.monthlyRent data.currency}}</strong></td>
                </tr>
                {{#if data.securityDeposit}}
                <tr>
                    <td>Security Deposit</td>
                    <td style="text-align: right;">{{formatCurrency data.securityDeposit data.currency}}</td>
                </tr>
                {{/if}}
                {{#if data.petDeposit}}
                <tr>
                    <td>Pet Deposit</td>
                    <td style="text-align: right;">{{formatCurrency data.petDeposit data.currency}}</td>
                </tr>
                {{/if}}
                {{#if data.moveInFee}}
                <tr>
                    <td>Move-in Fee</td>
                    <td style="text-align: right;">{{formatCurrency data.moveInFee data.currency}}</td>
                </tr>
                {{/if}}
            </table>
            
            <div class="subsection">
                <div class="subsection-title">Payment Schedule:</div>
                <ul class="terms-list">
                    <li>Rent is due on the <strong>{{data.rentDueDay}}</strong> day of each month</li>
                    <li>Payment must be received by the due date to avoid late fees</li>
                    {{#if data.lateFee}}
                    <li>Late Fee: <strong>{{formatCurrency data.lateFee data.currency}}</strong> if payment is received after <strong>{{data.gracePeriod}}</strong> days</li>
                    {{/if}}
                    {{#if data.paymentMethods}}
                    <li>Accepted Payment Methods: {{join data.paymentMethods ", "}}</li>
                    {{/if}}
                </ul>
            </div>
        </div>
    </div>
    
    <div class="section">
        <div class="section-number">3</div>
        <h2 class="section-title">Security Deposit</h2>
        <div class="section-content">
            <p>Tenant has deposited <strong>{{formatCurrency data.securityDeposit data.currency}}</strong> with Landlord as security for the performance of Tenant's obligations under this Agreement. The security deposit will be returned to Tenant within the time period required by state law after the termination of this Agreement, less any deductions for damages, unpaid rent, or other obligations.</p>
        </div>
    </div>
    
    <div class="section">
        <div class="section-number">4</div>
        <h2 class="section-title">Use of Premises</h2>
        <div class="section-content">
            <p>The premises shall be used and occupied by Tenant exclusively as a private residential dwelling. No part of the premises shall be used for any business, profession, or trade of any kind.</p>
            
            {{#if data.occupants}}
            <div class="subsection">
                <div class="subsection-title">Authorized Occupants:</div>
                <ul class="terms-list">
                    {{#each data.occupants}}
                    <li>{{this}}</li>
                    {{/each}}
                </ul>
            </div>
            {{/if}}
        </div>
    </div>
    
    <div class="section">
        <div class="section-number">5</div>
        <h2 class="section-title">Utilities and Services</h2>
        <div class="section-content">
            {{#if data.utilitiesIncluded}}
            <div class="subsection">
                <div class="subsection-title">Utilities Included in Rent:</div>
                <ul class="terms-list">
                    {{#each data.utilitiesIncluded}}
                    <li>{{this}}</li>
                    {{/each}}
                </ul>
            </div>
            {{/if}}
            
            {{#if data.utilitiesTenantResponsible}}
            <div class="subsection">
                <div class="subsection-title">Utilities Tenant is Responsible For:</div>
                <ul class="terms-list">
                    {{#each data.utilitiesTenantResponsible}}
                    <li>{{this}}</li>
                    {{/each}}
                </ul>
            </div>
            {{/if}}
        </div>
    </div>
    
    <div class="section">
        <div class="section-number">6</div>
        <h2 class="section-title">Maintenance and Repairs</h2>
        <div class="section-content">
            <p>Landlord shall maintain the premises in habitable condition and make necessary repairs to keep the premises in good working order. Tenant shall notify Landlord promptly of any needed repairs and shall maintain the premises in a clean and sanitary condition.</p>
            
            <div class="highlight-box">
                <h4>Tenant Responsibilities</h4>
                <ul class="terms-list">
                    <li>Keep the premises clean and sanitary</li>
                    <li>Dispose of all rubbish and garbage in a clean and sanitary manner</li>
                    <li>Use all utilities and appliances in a reasonable manner</li>
                    <li>Report any needed repairs or maintenance promptly to Landlord</li>
                    <li>Reimburse Landlord for repairs caused by Tenant's negligence or misuse</li>
                </ul>
            </div>
        </div>
    </div>
    
    <div class="section">
        <div class="section-number">7</div>
        <h2 class="section-title">Pets</h2>
        <div class="section-content">
            {{#if data.petsAllowed}}
            <p>Tenant is permitted to keep the following pet(s) on the premises:</p>
            {{#if data.pets}}
            <ul class="terms-list">
                {{#each data.pets}}
                <li>{{this.type}} - {{this.breed}} - {{this.name}} (Weight: {{this.weight}} lbs)</li>
                {{/each}}
            </ul>
            {{/if}}
            {{#if data.petDeposit}}
            <p>A pet deposit of <strong>{{formatCurrency data.petDeposit data.currency}}</strong> has been paid.</p>
            {{/if}}
            {{#if data.petRent}}
            <p>Monthly pet rent: <strong>{{formatCurrency data.petRent data.currency}}</strong></p>
            {{/if}}
            {{else}}
            <p><strong>No pets are allowed</strong> on the premises without prior written consent from Landlord.</p>
            {{/if}}
        </div>
    </div>
    
    <div class="section">
        <div class="section-number">8</div>
        <h2 class="section-title">Termination and Renewal</h2>
        <div class="section-content">
            <p>Either party may terminate this Agreement by providing written notice at least <strong>{{data.noticeRequired}}</strong> days prior to the desired termination date. Upon termination, Tenant shall vacate the premises and return all keys and access devices to Landlord.</p>
            
            {{#if data.renewalTerms}}
            <div class="subsection">
                <div class="subsection-title">Renewal Terms:</div>
                <p>{{data.renewalTerms}}</p>
            </div>
            {{/if}}
        </div>
    </div>
    
    {{#if data.additionalTerms}}
    <div class="section">
        <div class="section-number">9</div>
        <h2 class="section-title">Additional Terms and Conditions</h2>
        <div class="section-content">
            <ul class="terms-list">
                {{#each data.additionalTerms}}
                <li>{{this}}</li>
                {{/each}}
            </ul>
        </div>
    </div>
    {{/if}}
    
    <div class="signatures-section">
        <h2 class="signatures-title">Signatures</h2>
        <p style="text-align: center; margin-bottom: 30px;">By signing below, both parties acknowledge that they have read, understood, and agree to be bound by all terms and conditions of this Lease Agreement.</p>
        
        <div class="signature-blocks">
            <div class="signature-block">
                <div class="signature-label">LANDLORD</div>
                <div class="signature-line">
                    <strong>{{branding.companyName}}</strong>
                </div>
                <div class="signature-date">
                    Date: _______________________
                </div>
            </div>
            
            <div class="signature-block">
                <div class="signature-label">TENANT</div>
                <div class="signature-line">
                    <strong>{{data.tenant.name}}</strong>
                </div>
                <div class="signature-date">
                    Date: _______________________
                </div>
            </div>
        </div>
    </div>
    
    <div class="footer">
        <p>{{branding.companyName}} | {{branding.phone}} | {{branding.email}}</p>
        {{#if branding.website}}
        <p>{{branding.website}}</p>
        {{/if}}
        <p style="margin-top: 10px;">This document is a legally binding agreement. All parties should retain a copy for their records.</p>
    </div>
</body>
</html>$tpl_lease$,
    '',
    'Initial template version seeded from database migration',
    'published',
    CURRENT_TIMESTAMP, CURRENT_TIMESTAMP,
    '00000000-0000-0000-0000-000000000001'
) ON CONFLICT (template_id, version_number) DO NOTHING;

-- Template: Default Receipt Template (receipt)
INSERT INTO documents_management.templates (
    id, tenant_id, name, document_type, description,
    html_template, css_content, version_number,
    is_default, is_active, is_system_template,
    created_at, updated_at, created_by
) VALUES (
    '7a0a5a31-7c0b-4a6c-86a0-3b3f9a5c2d1e',
    '00000000-0000-0000-0000-000000000001',
    'Default Receipt Template',
    'receipt',
    'System default payment receipt template',
    $tpl_receipt$<!DOCTYPE html>
<html lang="{{metadata.language}}">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Receipt {{data.receiptNumber}}</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        
        body {
            font-family: 'Helvetica Neue', Arial, sans-serif;
            font-size: 13px;
            line-height: 1.6;
            color: #333;
            padding: 30px;
            max-width: 700px;
            margin: 0 auto;
        }
        
        .receipt-container {
            border: 3px solid {{branding.primaryColor}};
            padding: 30px;
            border-radius: 10px;
            background: white;
        }
        
        .header {
            text-align: center;
            margin-bottom: 30px;
            padding-bottom: 20px;
            border-bottom: 2px dashed #e0e0e0;
        }
        
        .company-logo img {
            max-height: 60px;
            margin-bottom: 15px;
        }
        
        .company-name {
            font-size: 22px;
            font-weight: bold;
            color: {{branding.primaryColor}};
            margin-bottom: 5px;
        }
        
        .company-details {
            color: #666;
            font-size: 11px;
            line-height: 1.8;
        }
        
        .receipt-title {
            text-align: center;
            margin-bottom: 30px;
        }
        
        .receipt-title h1 {
            font-size: 32px;
            color: {{branding.primaryColor}};
            margin-bottom: 10px;
            text-transform: uppercase;
            letter-spacing: 3px;
        }
        
        .receipt-badge {
            display: inline-block;
            background: linear-gradient(135deg, #4caf50 0%, #45a049 100%);
            color: white;
            padding: 8px 20px;
            border-radius: 20px;
            font-size: 12px;
            font-weight: bold;
            text-transform: uppercase;
        }
        
        .receipt-info {
            background: #f8f9fa;
            padding: 20px;
            border-radius: 5px;
            margin-bottom: 25px;
            display: grid;
            grid-template-columns: 1fr 1fr;
            gap: 15px;
        }
        
        .info-row {
            padding: 8px 0;
        }
        
        .info-label {
            font-weight: 600;
            color: #666;
            font-size: 11px;
            text-transform: uppercase;
            margin-bottom: 3px;
        }
        
        .info-value {
            color: #333;
            font-size: 14px;
        }
        
        .customer-info {
            margin-bottom: 25px;
            padding: 20px;
            background: #e8f5e9;
            border-radius: 5px;
            border-left: 4px solid #4caf50;
        }
        
        .customer-info h3 {
            font-size: 14px;
            color: #2e7d32;
            margin-bottom: 10px;
            text-transform: uppercase;
        }
        
        .customer-info address {
            font-style: normal;
            line-height: 1.8;
            color: #555;
        }
        
        .payment-details {
            background: #e3f2fd;
            padding: 25px;
            border-radius: 5px;
            margin-bottom: 25px;
            border-left: 4px solid #2196f3;
        }
        
        .payment-details h3 {
            font-size: 16px;
            color: #1565c0;
            margin-bottom: 15px;
            text-transform: uppercase;
        }
        
        .payment-table {
            width: 100%;
            border-collapse: collapse;
        }
        
        .payment-table td {
            padding: 10px 0;
            border-bottom: 1px solid rgba(0,0,0,0.1);
        }
        
        .payment-table td:first-child {
            font-weight: 600;
            color: #666;
            width: 40%;
        }
        
        .payment-table td:last-child {
            text-align: right;
            color: #333;
        }
        
        .amount-paid {
            background: linear-gradient(135deg, {{branding.primaryColor}} 0%, {{branding.secondaryColor}} 100%);
            color: white;
            padding: 25px;
            border-radius: 5px;
            margin: 25px 0;
            text-align: center;
        }
        
        .amount-paid .label {
            font-size: 14px;
            opacity: 0.9;
            margin-bottom: 5px;
            text-transform: uppercase;
            letter-spacing: 2px;
        }
        
        .amount-paid .amount {
            font-size: 42px;
            font-weight: bold;
        }
        
        .items-section {
            margin-bottom: 25px;
        }
        
        .items-section h3 {
            font-size: 14px;
            color: {{branding.primaryColor}};
            margin-bottom: 15px;
            text-transform: uppercase;
            padding-bottom: 10px;
            border-bottom: 2px solid #e0e0e0;
        }
        
        .items-list {
            list-style: none;
            padding: 0;
        }
        
        .items-list li {
            padding: 12px;
            border-bottom: 1px solid #f0f0f0;
            display: flex;
            justify-content: space-between;
            align-items: center;
        }
        
        .items-list li:hover {
            background: #f8f9fa;
        }
        
        .item-description {
            flex: 1;
        }
        
        .item-amount {
            font-weight: bold;
            color: {{branding.primaryColor}};
        }
        
        .notes {
            background: #fffbea;
            padding: 20px;
            border-radius: 5px;
            margin-bottom: 25px;
            border-left: 4px solid #ffa500;
        }
        
        .notes h4 {
            color: #e65100;
            margin-bottom: 10px;
            font-size: 12px;
            text-transform: uppercase;
        }
        
        .notes p {
            color: #555;
            line-height: 1.8;
        }
        
        .footer {
            text-align: center;
            padding-top: 25px;
            border-top: 2px dashed #e0e0e0;
            color: #888;
            font-size: 11px;
        }
        
        .footer p {
            margin: 5px 0;
        }
        
        .thank-you {
            font-size: 16px;
            color: {{branding.primaryColor}};
            font-weight: bold;
            margin-bottom: 15px;
        }
        
        @media print {
            body {
                padding: 15px;
            }
            
            .receipt-container {
                border: 2px solid #333;
            }
        }
    </style>
</head>
<body>
    <div class="receipt-container">
        <div class="header">
            {{#if branding.logoUrl}}
            <div class="company-logo">
                <img src="{{branding.logoUrl}}" alt="{{branding.companyName}}">
            </div>
            {{/if}}
            <div class="company-name">{{branding.companyName}}</div>
            <div class="company-details">
                {{#if branding.address}}{{branding.address}}<br>{{/if}}
                {{#if branding.city}}{{branding.city}}, {{/if}}{{#if branding.state}}{{branding.state}} {{/if}}{{#if branding.zipCode}}{{branding.zipCode}}{{/if}}<br>
                {{#if branding.phone}}{{branding.phone}} | {{/if}}{{#if branding.email}}{{branding.email}}{{/if}}
            </div>
        </div>
        
        <div class="receipt-title">
            <h1>RECEIPT</h1>
            <span class="receipt-badge">✓ Payment Received</span>
        </div>
        
        <div class="receipt-info">
            <div class="info-row">
                <div class="info-label">Receipt Number</div>
                <div class="info-value">{{data.receiptNumber}}</div>
            </div>
            <div class="info-row">
                <div class="info-label">Date</div>
                <div class="info-value">{{formatDate data.receiptDate "DD MMM YYYY"}}</div>
            </div>
            <div class="info-row">
                <div class="info-label">Payment Method</div>
                <div class="info-value">{{upperCase data.paymentMethod}}</div>
            </div>
            {{#if data.transactionId}}
            <div class="info-row">
                <div class="info-label">Transaction ID</div>
                <div class="info-value">{{data.transactionId}}</div>
            </div>
            {{/if}}
        </div>
        
        <div class="customer-info">
            <h3>Received From</h3>
            <address>
                <strong>{{data.customer.name}}</strong><br>
                {{#if data.customer.company}}{{data.customer.company}}<br>{{/if}}
                {{#if data.customer.address}}{{data.customer.address}}<br>{{/if}}
                {{#if data.customer.city}}{{data.customer.city}}, {{/if}}{{#if data.customer.state}}{{data.customer.state}} {{/if}}{{#if data.customer.zipCode}}{{data.customer.zipCode}}{{/if}}<br>
                {{#if data.customer.email}}{{data.customer.email}}{{/if}}
            </address>
        </div>
        
        <div class="amount-paid">
            <div class="label">Total Amount Paid</div>
            <div class="amount">{{formatCurrency data.amountPaid}}</div>
        </div>
        
        {{#if data.items}}
        <div class="items-section">
            <h3>Payment For</h3>
            <ul class="items-list">
                {{#each data.items}}
                <li>
                    <div class="item-description">
                        <strong>{{this.description}}</strong>
                        {{#if this.details}}
                        <div style="font-size: 11px; color: #888; margin-top: 3px;">{{this.details}}</div>
                        {{/if}}
                    </div>
                    <div class="item-amount">{{formatCurrency this.amount}}</div>
                </li>
                {{/each}}
            </ul>
        </div>
        {{/if}}
        
        <div class="payment-details">
            <h3>Payment Details</h3>
            <table class="payment-table">
                {{#if data.invoiceNumber}}
                <tr>
                    <td>Invoice Number:</td>
                    <td>{{data.invoiceNumber}}</td>
                </tr>
                {{/if}}
                <tr>
                    <td>Payment Method:</td>
                    <td>{{upperCase data.paymentMethod}}</td>
                </tr>
                {{#if data.checkNumber}}
                <tr>
                    <td>Check Number:</td>
                    <td>{{data.checkNumber}}</td>
                </tr>
                {{/if}}
                {{#if data.lastFourDigits}}
                <tr>
                    <td>Card Last 4 Digits:</td>
                    <td>****{{data.lastFourDigits}}</td>
                </tr>
                {{/if}}
                {{#if data.transactionId}}
                <tr>
                    <td>Transaction ID:</td>
                    <td>{{data.transactionId}}</td>
                </tr>
                {{/if}}
                <tr>
                    <td>Payment Date:</td>
                    <td>{{formatDate data.receiptDate "DD MMM YYYY"}}</td>
                </tr>
                <tr style="border-top: 2px solid rgba(0,0,0,0.2);">
                    <td><strong>Amount Paid:</strong></td>
                    <td><strong>{{formatCurrency data.amountPaid}}</strong></td>
                </tr>
            </table>
        </div>
        
        {{#if data.notes}}
        <div class="notes">
            <h4>Notes</h4>
            <p>{{data.notes}}</p>
        </div>
        {{/if}}
        
        <div class="footer">
            <p class="thank-you">Thank you for your payment!</p>
            {{#if branding.footerText}}
            <p>{{branding.footerText}}</p>
            {{/if}}
            <p>{{branding.companyName}} | {{branding.phone}} | {{branding.email}}</p>
            {{#if branding.website}}
            <p>{{branding.website}}</p>
            {{/if}}
            <p style="margin-top: 15px;">This receipt is valid proof of payment. Please keep for your records.</p>
        </div>
    </div>
</body>
</html>$tpl_receipt$,
    '',
    1,
    false, true, true,
    CURRENT_TIMESTAMP, CURRENT_TIMESTAMP,
    '00000000-0000-0000-0000-000000000001'
) ON CONFLICT (id) DO NOTHING;

-- Version for receipt template
INSERT INTO documents_management.template_versions (
    id, template_id, version_number,
    html_template, css_content, changelog,
    status, published_at, created_at, created_by
) VALUES (
    gen_random_uuid(),
    '7a0a5a31-7c0b-4a6c-86a0-3b3f9a5c2d1e',
    1,
    $tpl_receipt$<!DOCTYPE html>
<html lang="{{metadata.language}}">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Receipt {{data.receiptNumber}}</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        
        body {
            font-family: 'Helvetica Neue', Arial, sans-serif;
            font-size: 13px;
            line-height: 1.6;
            color: #333;
            padding: 30px;
            max-width: 700px;
            margin: 0 auto;
        }
        
        .receipt-container {
            border: 3px solid {{branding.primaryColor}};
            padding: 30px;
            border-radius: 10px;
            background: white;
        }
        
        .header {
            text-align: center;
            margin-bottom: 30px;
            padding-bottom: 20px;
            border-bottom: 2px dashed #e0e0e0;
        }
        
        .company-logo img {
            max-height: 60px;
            margin-bottom: 15px;
        }
        
        .company-name {
            font-size: 22px;
            font-weight: bold;
            color: {{branding.primaryColor}};
            margin-bottom: 5px;
        }
        
        .company-details {
            color: #666;
            font-size: 11px;
            line-height: 1.8;
        }
        
        .receipt-title {
            text-align: center;
            margin-bottom: 30px;
        }
        
        .receipt-title h1 {
            font-size: 32px;
            color: {{branding.primaryColor}};
            margin-bottom: 10px;
            text-transform: uppercase;
            letter-spacing: 3px;
        }
        
        .receipt-badge {
            display: inline-block;
            background: linear-gradient(135deg, #4caf50 0%, #45a049 100%);
            color: white;
            padding: 8px 20px;
            border-radius: 20px;
            font-size: 12px;
            font-weight: bold;
            text-transform: uppercase;
        }
        
        .receipt-info {
            background: #f8f9fa;
            padding: 20px;
            border-radius: 5px;
            margin-bottom: 25px;
            display: grid;
            grid-template-columns: 1fr 1fr;
            gap: 15px;
        }
        
        .info-row {
            padding: 8px 0;
        }
        
        .info-label {
            font-weight: 600;
            color: #666;
            font-size: 11px;
            text-transform: uppercase;
            margin-bottom: 3px;
        }
        
        .info-value {
            color: #333;
            font-size: 14px;
        }
        
        .customer-info {
            margin-bottom: 25px;
            padding: 20px;
            background: #e8f5e9;
            border-radius: 5px;
            border-left: 4px solid #4caf50;
        }
        
        .customer-info h3 {
            font-size: 14px;
            color: #2e7d32;
            margin-bottom: 10px;
            text-transform: uppercase;
        }
        
        .customer-info address {
            font-style: normal;
            line-height: 1.8;
            color: #555;
        }
        
        .payment-details {
            background: #e3f2fd;
            padding: 25px;
            border-radius: 5px;
            margin-bottom: 25px;
            border-left: 4px solid #2196f3;
        }
        
        .payment-details h3 {
            font-size: 16px;
            color: #1565c0;
            margin-bottom: 15px;
            text-transform: uppercase;
        }
        
        .payment-table {
            width: 100%;
            border-collapse: collapse;
        }
        
        .payment-table td {
            padding: 10px 0;
            border-bottom: 1px solid rgba(0,0,0,0.1);
        }
        
        .payment-table td:first-child {
            font-weight: 600;
            color: #666;
            width: 40%;
        }
        
        .payment-table td:last-child {
            text-align: right;
            color: #333;
        }
        
        .amount-paid {
            background: linear-gradient(135deg, {{branding.primaryColor}} 0%, {{branding.secondaryColor}} 100%);
            color: white;
            padding: 25px;
            border-radius: 5px;
            margin: 25px 0;
            text-align: center;
        }
        
        .amount-paid .label {
            font-size: 14px;
            opacity: 0.9;
            margin-bottom: 5px;
            text-transform: uppercase;
            letter-spacing: 2px;
        }
        
        .amount-paid .amount {
            font-size: 42px;
            font-weight: bold;
        }
        
        .items-section {
            margin-bottom: 25px;
        }
        
        .items-section h3 {
            font-size: 14px;
            color: {{branding.primaryColor}};
            margin-bottom: 15px;
            text-transform: uppercase;
            padding-bottom: 10px;
            border-bottom: 2px solid #e0e0e0;
        }
        
        .items-list {
            list-style: none;
            padding: 0;
        }
        
        .items-list li {
            padding: 12px;
            border-bottom: 1px solid #f0f0f0;
            display: flex;
            justify-content: space-between;
            align-items: center;
        }
        
        .items-list li:hover {
            background: #f8f9fa;
        }
        
        .item-description {
            flex: 1;
        }
        
        .item-amount {
            font-weight: bold;
            color: {{branding.primaryColor}};
        }
        
        .notes {
            background: #fffbea;
            padding: 20px;
            border-radius: 5px;
            margin-bottom: 25px;
            border-left: 4px solid #ffa500;
        }
        
        .notes h4 {
            color: #e65100;
            margin-bottom: 10px;
            font-size: 12px;
            text-transform: uppercase;
        }
        
        .notes p {
            color: #555;
            line-height: 1.8;
        }
        
        .footer {
            text-align: center;
            padding-top: 25px;
            border-top: 2px dashed #e0e0e0;
            color: #888;
            font-size: 11px;
        }
        
        .footer p {
            margin: 5px 0;
        }
        
        .thank-you {
            font-size: 16px;
            color: {{branding.primaryColor}};
            font-weight: bold;
            margin-bottom: 15px;
        }
        
        @media print {
            body {
                padding: 15px;
            }
            
            .receipt-container {
                border: 2px solid #333;
            }
        }
    </style>
</head>
<body>
    <div class="receipt-container">
        <div class="header">
            {{#if branding.logoUrl}}
            <div class="company-logo">
                <img src="{{branding.logoUrl}}" alt="{{branding.companyName}}">
            </div>
            {{/if}}
            <div class="company-name">{{branding.companyName}}</div>
            <div class="company-details">
                {{#if branding.address}}{{branding.address}}<br>{{/if}}
                {{#if branding.city}}{{branding.city}}, {{/if}}{{#if branding.state}}{{branding.state}} {{/if}}{{#if branding.zipCode}}{{branding.zipCode}}{{/if}}<br>
                {{#if branding.phone}}{{branding.phone}} | {{/if}}{{#if branding.email}}{{branding.email}}{{/if}}
            </div>
        </div>
        
        <div class="receipt-title">
            <h1>RECEIPT</h1>
            <span class="receipt-badge">✓ Payment Received</span>
        </div>
        
        <div class="receipt-info">
            <div class="info-row">
                <div class="info-label">Receipt Number</div>
                <div class="info-value">{{data.receiptNumber}}</div>
            </div>
            <div class="info-row">
                <div class="info-label">Date</div>
                <div class="info-value">{{formatDate data.receiptDate "DD MMM YYYY"}}</div>
            </div>
            <div class="info-row">
                <div class="info-label">Payment Method</div>
                <div class="info-value">{{upperCase data.paymentMethod}}</div>
            </div>
            {{#if data.transactionId}}
            <div class="info-row">
                <div class="info-label">Transaction ID</div>
                <div class="info-value">{{data.transactionId}}</div>
            </div>
            {{/if}}
        </div>
        
        <div class="customer-info">
            <h3>Received From</h3>
            <address>
                <strong>{{data.customer.name}}</strong><br>
                {{#if data.customer.company}}{{data.customer.company}}<br>{{/if}}
                {{#if data.customer.address}}{{data.customer.address}}<br>{{/if}}
                {{#if data.customer.city}}{{data.customer.city}}, {{/if}}{{#if data.customer.state}}{{data.customer.state}} {{/if}}{{#if data.customer.zipCode}}{{data.customer.zipCode}}{{/if}}<br>
                {{#if data.customer.email}}{{data.customer.email}}{{/if}}
            </address>
        </div>
        
        <div class="amount-paid">
            <div class="label">Total Amount Paid</div>
            <div class="amount">{{formatCurrency data.amountPaid}}</div>
        </div>
        
        {{#if data.items}}
        <div class="items-section">
            <h3>Payment For</h3>
            <ul class="items-list">
                {{#each data.items}}
                <li>
                    <div class="item-description">
                        <strong>{{this.description}}</strong>
                        {{#if this.details}}
                        <div style="font-size: 11px; color: #888; margin-top: 3px;">{{this.details}}</div>
                        {{/if}}
                    </div>
                    <div class="item-amount">{{formatCurrency this.amount}}</div>
                </li>
                {{/each}}
            </ul>
        </div>
        {{/if}}
        
        <div class="payment-details">
            <h3>Payment Details</h3>
            <table class="payment-table">
                {{#if data.invoiceNumber}}
                <tr>
                    <td>Invoice Number:</td>
                    <td>{{data.invoiceNumber}}</td>
                </tr>
                {{/if}}
                <tr>
                    <td>Payment Method:</td>
                    <td>{{upperCase data.paymentMethod}}</td>
                </tr>
                {{#if data.checkNumber}}
                <tr>
                    <td>Check Number:</td>
                    <td>{{data.checkNumber}}</td>
                </tr>
                {{/if}}
                {{#if data.lastFourDigits}}
                <tr>
                    <td>Card Last 4 Digits:</td>
                    <td>****{{data.lastFourDigits}}</td>
                </tr>
                {{/if}}
                {{#if data.transactionId}}
                <tr>
                    <td>Transaction ID:</td>
                    <td>{{data.transactionId}}</td>
                </tr>
                {{/if}}
                <tr>
                    <td>Payment Date:</td>
                    <td>{{formatDate data.receiptDate "DD MMM YYYY"}}</td>
                </tr>
                <tr style="border-top: 2px solid rgba(0,0,0,0.2);">
                    <td><strong>Amount Paid:</strong></td>
                    <td><strong>{{formatCurrency data.amountPaid}}</strong></td>
                </tr>
            </table>
        </div>
        
        {{#if data.notes}}
        <div class="notes">
            <h4>Notes</h4>
            <p>{{data.notes}}</p>
        </div>
        {{/if}}
        
        <div class="footer">
            <p class="thank-you">Thank you for your payment!</p>
            {{#if branding.footerText}}
            <p>{{branding.footerText}}</p>
            {{/if}}
            <p>{{branding.companyName}} | {{branding.phone}} | {{branding.email}}</p>
            {{#if branding.website}}
            <p>{{branding.website}}</p>
            {{/if}}
            <p style="margin-top: 15px;">This receipt is valid proof of payment. Please keep for your records.</p>
        </div>
    </div>
</body>
</html>$tpl_receipt$,
    '',
    'Initial template version seeded from database migration',
    'published',
    CURRENT_TIMESTAMP, CURRENT_TIMESTAMP,
    '00000000-0000-0000-0000-000000000001'
) ON CONFLICT (template_id, version_number) DO NOTHING;

-- Template: Default Letter Template (letter)
INSERT INTO documents_management.templates (
    id, tenant_id, name, document_type, description,
    html_template, css_content, version_number,
    is_default, is_active, is_system_template,
    created_at, updated_at, created_by
) VALUES (
    '0f1e2d3c-4b5a-6978-8091-a2b3c4d5e6f7',
    '00000000-0000-0000-0000-000000000001',
    'Default Letter Template',
    'letter',
    'System default formal business letter template',
    $tpl_letter$<!DOCTYPE html>
<html lang="{{metadata.language}}">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Letter - {{data.subject}}</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        
        body {
            font-family: Georgia, 'Times New Roman', serif;
            font-size: 12px;
            line-height: 1.8;
            color: #333;
            padding: 40px 60px;
            max-width: 850px;
            margin: 0 auto;
        }
        
        .letterhead {
            margin-bottom: 40px;
            padding-bottom: 20px;
            border-bottom: 1px solid #e0e0e0;
        }
        
        .company-logo {
            margin-bottom: 20px;
        }
        
        .company-logo img {
            max-height: 60px;
        }
        
        .company-info {
            color: #666;
            font-size: 11px;
            line-height: 1.6;
        }
        
        .company-name {
            font-size: 18px;
            font-weight: bold;
            color: {{branding.primaryColor}};
            margin-bottom: 8px;
        }
        
        .letter-date {
            text-align: right;
            margin-bottom: 30px;
            color: #666;
        }
        
        .recipient-address {
            margin-bottom: 30px;
            font-style: normal;
            line-height: 1.8;
        }
        
        .recipient-address strong {
            color: #333;
            font-size: 13px;
        }
        
        .subject-line {
            margin-bottom: 30px;
            padding: 15px 20px;
            background: #f8f9fa;
            border-left: 4px solid {{branding.primaryColor}};
            border-radius: 3px;
        }
        
        .subject-line strong {
            color: {{branding.primaryColor}};
            text-transform: uppercase;
            font-size: 11px;
            letter-spacing: 1px;
        }
        
        .subject-line .subject-text {
            margin-top: 5px;
            color: #333;
            font-size: 14px;
            font-weight: 600;
        }
        
        .salutation {
            margin-bottom: 20px;
            font-size: 13px;
        }
        
        .letter-body {
            margin-bottom: 30px;
            text-align: justify;
        }
        
        .letter-body p {
            margin-bottom: 15px;
        }
        
        .letter-body ul, .letter-body ol {
            margin: 15px 0 15px 30px;
        }
        
        .letter-body li {
            margin-bottom: 8px;
        }
        
        .highlight-box {
            background: #fffbea;
            border-left: 4px solid #ffa500;
            padding: 20px;
            margin: 20px 0;
            border-radius: 3px;
        }
        
        .highlight-box h4 {
            color: #e65100;
            margin-bottom: 10px;
            font-size: 13px;
        }
        
        .closing {
            margin-top: 40px;
            margin-bottom: 10px;
        }
        
        .signature-section {
            margin-top: 60px;
            margin-bottom: 40px;
        }
        
        .signature-line {
            border-top: 2px solid #333;
            width: 300px;
            margin-top: 50px;
            padding-top: 10px;
        }
        
        .signature-name {
            font-weight: bold;
            color: #333;
            margin-bottom: 3px;
        }
        
        .signature-title {
            color: #666;
            font-size: 11px;
        }
        
        .enclosures {
            margin-top: 30px;
            padding-top: 20px;
            border-top: 1px solid #e0e0e0;
        }
        
        .enclosures-label {
            font-weight: bold;
            color: #666;
            font-size: 11px;
            text-transform: uppercase;
            margin-bottom: 8px;
        }
        
        .enclosures-list {
            list-style: none;
            padding-left: 20px;
        }
        
        .enclosures-list li:before {
            content: "→";
            margin-right: 10px;
            color: {{branding.primaryColor}};
        }
        
        .footer {
            margin-top: 40px;
            padding-top: 20px;
            border-top: 1px solid #e0e0e0;
            text-align: center;
            color: #888;
            font-size: 10px;
        }
        
        @media print {
            body {
                padding: 30px;
            }
        }
    </style>
</head>
<body>
    <div class="letterhead">
        {{#if branding.logoUrl}}
        <div class="company-logo">
            <img src="{{branding.logoUrl}}" alt="{{branding.companyName}}">
        </div>
        {{/if}}
        <div class="company-name">{{branding.companyName}}</div>
        <div class="company-info">
            {{#if branding.address}}{{branding.address}}<br>{{/if}}
            {{#if branding.city}}{{branding.city}}, {{/if}}{{#if branding.state}}{{branding.state}} {{/if}}{{#if branding.zipCode}}{{branding.zipCode}}{{/if}}<br>
            {{#if branding.phone}}Phone: {{branding.phone}} | {{/if}}{{#if branding.email}}Email: {{branding.email}}{{/if}}
        </div>
    </div>
    
    <div class="letter-date">
        {{formatDate data.letterDate "DD MMM YYYY"}}
    </div>
    
    <address class="recipient-address">
        <strong>{{data.recipient.name}}</strong><br>
        {{#if data.recipient.company}}{{data.recipient.company}}<br>{{/if}}
        {{#if data.recipient.address}}{{data.recipient.address}}<br>{{/if}}
        {{#if data.recipient.city}}{{data.recipient.city}}, {{/if}}{{#if data.recipient.state}}{{data.recipient.state}} {{/if}}{{#if data.recipient.zipCode}}{{data.recipient.zipCode}}{{/if}}
    </address>
    
    {{#if data.subject}}
    <div class="subject-line">
        <strong>Re:</strong>
        <div class="subject-text">{{data.subject}}</div>
    </div>
    {{/if}}
    
    <div class="salutation">
        {{#if data.salutation}}
        {{data.salutation}}
        {{else}}
        Dear {{data.recipient.name}},
        {{/if}}
    </div>
    
    <div class="letter-body">
        {{{data.body}}}
    </div>
    
    {{#if data.closing}}
    <div class="closing">
        {{data.closing}}
    </div>
    {{else}}
    <div class="closing">
        Sincerely,
    </div>
    {{/if}}
    
    <div class="signature-section">
        <div class="signature-line">
            {{#if data.signer.name}}
            <div class="signature-name">{{data.signer.name}}</div>
            {{else}}
            <div class="signature-name">{{branding.companyName}}</div>
            {{/if}}
            {{#if data.signer.title}}
            <div class="signature-title">{{data.signer.title}}</div>
            {{/if}}
            {{#if data.signer.email}}
            <div class="signature-title">{{data.signer.email}}</div>
            {{/if}}
            {{#if data.signer.phone}}
            <div class="signature-title">{{data.signer.phone}}</div>
            {{/if}}
        </div>
    </div>
    
    {{#if data.enclosures}}
    <div class="enclosures">
        <div class="enclosures-label">Enclosures:</div>
        <ul class="enclosures-list">
            {{#each data.enclosures}}
            <li>{{this}}</li>
            {{/each}}
        </ul>
    </div>
    {{/if}}
    
    {{#if data.cc}}
    <div class="enclosures" style="border-top: none; padding-top: 10px;">
        <div class="enclosures-label">CC:</div>
        <ul class="enclosures-list">
            {{#each data.cc}}
            <li>{{this}}</li>
            {{/each}}
        </ul>
    </div>
    {{/if}}
    
    <div class="footer">
        {{#if branding.footerText}}
        <p>{{branding.footerText}}</p>
        {{/if}}
        <p>{{branding.companyName}} | {{branding.phone}} | {{branding.email}}</p>
        {{#if branding.website}}
        <p>{{branding.website}}</p>
        {{/if}}
    </div>
</body>
</html>$tpl_letter$,
    '',
    1,
    false, true, true,
    CURRENT_TIMESTAMP, CURRENT_TIMESTAMP,
    '00000000-0000-0000-0000-000000000001'
) ON CONFLICT (id) DO NOTHING;

-- Version for letter template
INSERT INTO documents_management.template_versions (
    id, template_id, version_number,
    html_template, css_content, changelog,
    status, published_at, created_at, created_by
) VALUES (
    gen_random_uuid(),
    '0f1e2d3c-4b5a-6978-8091-a2b3c4d5e6f7',
    1,
    $tpl_letter$<!DOCTYPE html>
<html lang="{{metadata.language}}">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Letter - {{data.subject}}</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        
        body {
            font-family: Georgia, 'Times New Roman', serif;
            font-size: 12px;
            line-height: 1.8;
            color: #333;
            padding: 40px 60px;
            max-width: 850px;
            margin: 0 auto;
        }
        
        .letterhead {
            margin-bottom: 40px;
            padding-bottom: 20px;
            border-bottom: 1px solid #e0e0e0;
        }
        
        .company-logo {
            margin-bottom: 20px;
        }
        
        .company-logo img {
            max-height: 60px;
        }
        
        .company-info {
            color: #666;
            font-size: 11px;
            line-height: 1.6;
        }
        
        .company-name {
            font-size: 18px;
            font-weight: bold;
            color: {{branding.primaryColor}};
            margin-bottom: 8px;
        }
        
        .letter-date {
            text-align: right;
            margin-bottom: 30px;
            color: #666;
        }
        
        .recipient-address {
            margin-bottom: 30px;
            font-style: normal;
            line-height: 1.8;
        }
        
        .recipient-address strong {
            color: #333;
            font-size: 13px;
        }
        
        .subject-line {
            margin-bottom: 30px;
            padding: 15px 20px;
            background: #f8f9fa;
            border-left: 4px solid {{branding.primaryColor}};
            border-radius: 3px;
        }
        
        .subject-line strong {
            color: {{branding.primaryColor}};
            text-transform: uppercase;
            font-size: 11px;
            letter-spacing: 1px;
        }
        
        .subject-line .subject-text {
            margin-top: 5px;
            color: #333;
            font-size: 14px;
            font-weight: 600;
        }
        
        .salutation {
            margin-bottom: 20px;
            font-size: 13px;
        }
        
        .letter-body {
            margin-bottom: 30px;
            text-align: justify;
        }
        
        .letter-body p {
            margin-bottom: 15px;
        }
        
        .letter-body ul, .letter-body ol {
            margin: 15px 0 15px 30px;
        }
        
        .letter-body li {
            margin-bottom: 8px;
        }
        
        .highlight-box {
            background: #fffbea;
            border-left: 4px solid #ffa500;
            padding: 20px;
            margin: 20px 0;
            border-radius: 3px;
        }
        
        .highlight-box h4 {
            color: #e65100;
            margin-bottom: 10px;
            font-size: 13px;
        }
        
        .closing {
            margin-top: 40px;
            margin-bottom: 10px;
        }
        
        .signature-section {
            margin-top: 60px;
            margin-bottom: 40px;
        }
        
        .signature-line {
            border-top: 2px solid #333;
            width: 300px;
            margin-top: 50px;
            padding-top: 10px;
        }
        
        .signature-name {
            font-weight: bold;
            color: #333;
            margin-bottom: 3px;
        }
        
        .signature-title {
            color: #666;
            font-size: 11px;
        }
        
        .enclosures {
            margin-top: 30px;
            padding-top: 20px;
            border-top: 1px solid #e0e0e0;
        }
        
        .enclosures-label {
            font-weight: bold;
            color: #666;
            font-size: 11px;
            text-transform: uppercase;
            margin-bottom: 8px;
        }
        
        .enclosures-list {
            list-style: none;
            padding-left: 20px;
        }
        
        .enclosures-list li:before {
            content: "→";
            margin-right: 10px;
            color: {{branding.primaryColor}};
        }
        
        .footer {
            margin-top: 40px;
            padding-top: 20px;
            border-top: 1px solid #e0e0e0;
            text-align: center;
            color: #888;
            font-size: 10px;
        }
        
        @media print {
            body {
                padding: 30px;
            }
        }
    </style>
</head>
<body>
    <div class="letterhead">
        {{#if branding.logoUrl}}
        <div class="company-logo">
            <img src="{{branding.logoUrl}}" alt="{{branding.companyName}}">
        </div>
        {{/if}}
        <div class="company-name">{{branding.companyName}}</div>
        <div class="company-info">
            {{#if branding.address}}{{branding.address}}<br>{{/if}}
            {{#if branding.city}}{{branding.city}}, {{/if}}{{#if branding.state}}{{branding.state}} {{/if}}{{#if branding.zipCode}}{{branding.zipCode}}{{/if}}<br>
            {{#if branding.phone}}Phone: {{branding.phone}} | {{/if}}{{#if branding.email}}Email: {{branding.email}}{{/if}}
        </div>
    </div>
    
    <div class="letter-date">
        {{formatDate data.letterDate "DD MMM YYYY"}}
    </div>
    
    <address class="recipient-address">
        <strong>{{data.recipient.name}}</strong><br>
        {{#if data.recipient.company}}{{data.recipient.company}}<br>{{/if}}
        {{#if data.recipient.address}}{{data.recipient.address}}<br>{{/if}}
        {{#if data.recipient.city}}{{data.recipient.city}}, {{/if}}{{#if data.recipient.state}}{{data.recipient.state}} {{/if}}{{#if data.recipient.zipCode}}{{data.recipient.zipCode}}{{/if}}
    </address>
    
    {{#if data.subject}}
    <div class="subject-line">
        <strong>Re:</strong>
        <div class="subject-text">{{data.subject}}</div>
    </div>
    {{/if}}
    
    <div class="salutation">
        {{#if data.salutation}}
        {{data.salutation}}
        {{else}}
        Dear {{data.recipient.name}},
        {{/if}}
    </div>
    
    <div class="letter-body">
        {{{data.body}}}
    </div>
    
    {{#if data.closing}}
    <div class="closing">
        {{data.closing}}
    </div>
    {{else}}
    <div class="closing">
        Sincerely,
    </div>
    {{/if}}
    
    <div class="signature-section">
        <div class="signature-line">
            {{#if data.signer.name}}
            <div class="signature-name">{{data.signer.name}}</div>
            {{else}}
            <div class="signature-name">{{branding.companyName}}</div>
            {{/if}}
            {{#if data.signer.title}}
            <div class="signature-title">{{data.signer.title}}</div>
            {{/if}}
            {{#if data.signer.email}}
            <div class="signature-title">{{data.signer.email}}</div>
            {{/if}}
            {{#if data.signer.phone}}
            <div class="signature-title">{{data.signer.phone}}</div>
            {{/if}}
        </div>
    </div>
    
    {{#if data.enclosures}}
    <div class="enclosures">
        <div class="enclosures-label">Enclosures:</div>
        <ul class="enclosures-list">
            {{#each data.enclosures}}
            <li>{{this}}</li>
            {{/each}}
        </ul>
    </div>
    {{/if}}
    
    {{#if data.cc}}
    <div class="enclosures" style="border-top: none; padding-top: 10px;">
        <div class="enclosures-label">CC:</div>
        <ul class="enclosures-list">
            {{#each data.cc}}
            <li>{{this}}</li>
            {{/each}}
        </ul>
    </div>
    {{/if}}
    
    <div class="footer">
        {{#if branding.footerText}}
        <p>{{branding.footerText}}</p>
        {{/if}}
        <p>{{branding.companyName}} | {{branding.phone}} | {{branding.email}}</p>
        {{#if branding.website}}
        <p>{{branding.website}}</p>
        {{/if}}
    </div>
</body>
</html>$tpl_letter$,
    '',
    'Initial template version seeded from database migration',
    'published',
    CURRENT_TIMESTAMP, CURRENT_TIMESTAMP,
    '00000000-0000-0000-0000-000000000001'
) ON CONFLICT (template_id, version_number) DO NOTHING;

-- Template: Default Notice Template (notice)
INSERT INTO documents_management.templates (
    id, tenant_id, name, document_type, description,
    html_template, css_content, version_number,
    is_default, is_active, is_system_template,
    created_at, updated_at, created_by
) VALUES (
    '12345678-90ab-cdef-1234-567890abcdef',
    '00000000-0000-0000-0000-000000000001',
    'Default Notice Template',
    'notice',
    'System default official notice template',
    $tpl_notice$<!DOCTYPE html>
<html lang="{{metadata.language}}">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{data.noticeType}} - {{data.subject}}</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        
        body {
            font-family: 'Helvetica Neue', Arial, sans-serif;
            font-size: 12px;
            line-height: 1.8;
            color: #333;
            padding: 40px;
            max-width: 850px;
            margin: 0 auto;
        }
        
        .notice-container {
            border: 4px solid {{branding.primaryColor}};
            padding: 0;
            border-radius: 10px;
            overflow: hidden;
        }
        
        .notice-header {
            background: linear-gradient(135deg, {{branding.primaryColor}} 0%, {{branding.secondaryColor}} 100%);
            color: white;
            padding: 30px;
            text-align: center;
        }
        
        .company-logo {
            margin-bottom: 15px;
        }
        
        .company-logo img {
            max-height: 50px;
            filter: brightness(0) invert(1);
        }
        
        .company-name {
            font-size: 20px;
            font-weight: bold;
            margin-bottom: 20px;
        }
        
        .notice-type {
            font-size: 32px;
            font-weight: bold;
            text-transform: uppercase;
            letter-spacing: 3px;
            margin-bottom: 10px;
        }
        
        .notice-badge {
            display: inline-block;
            background: rgba(255, 255, 255, 0.2);
            padding: 8px 20px;
            border-radius: 20px;
            font-size: 11px;
            text-transform: uppercase;
            letter-spacing: 2px;
        }
        
        .notice-content {
            padding: 40px;
        }
        
        .notice-meta {
            background: #f8f9fa;
            padding: 20px;
            border-radius: 5px;
            margin-bottom: 30px;
            display: grid;
            grid-template-columns: repeat(2, 1fr);
            gap: 15px;
        }
        
        .meta-item {
            padding: 10px;
        }
        
        .meta-label {
            font-size: 10px;
            text-transform: uppercase;
            color: #666;
            font-weight: 600;
            letter-spacing: 1px;
            margin-bottom: 5px;
        }
        
        .meta-value {
            font-size: 14px;
            color: #333;
            font-weight: 600;
        }
        
        .parties-section {
            display: grid;
            grid-template-columns: 1fr 1fr;
            gap: 20px;
            margin-bottom: 30px;
        }
        
        .party-box {
            background: #f8f9fa;
            padding: 20px;
            border-radius: 5px;
            border-left: 4px solid {{branding.primaryColor}};
        }
        
        .party-label {
            font-size: 11px;
            text-transform: uppercase;
            color: {{branding.primaryColor}};
            font-weight: bold;
            letter-spacing: 1px;
            margin-bottom: 10px;
        }
        
        .party-box address {
            font-style: normal;
            line-height: 1.8;
            color: #555;
        }
        
        .important-notice {
            background: #fff3e0;
            border: 3px solid #ff9800;
            padding: 25px;
            border-radius: 5px;
            margin: 30px 0;
            position: relative;
        }
        
        .important-notice:before {
            content: "⚠";
            position: absolute;
            top: -20px;
            left: 50%;
            transform: translateX(-50%);
            background: #ff9800;
            color: white;
            width: 40px;
            height: 40px;
            border-radius: 50%;
            display: flex;
            align-items: center;
            justify-content: center;
            font-size: 24px;
        }
        
        .important-notice h3 {
            color: #e65100;
            text-align: center;
            margin-bottom: 15px;
            margin-top: 10px;
            font-size: 16px;
            text-transform: uppercase;
        }
        
        .important-notice p {
            text-align: center;
            color: #555;
            font-size: 13px;
            line-height: 1.8;
        }
        
        .notice-body {
            margin: 30px 0;
        }
        
        .notice-body h3 {
            color: {{branding.primaryColor}};
            font-size: 16px;
            margin: 25px 0 15px 0;
            padding-bottom: 10px;
            border-bottom: 2px solid #e0e0e0;
        }
        
        .notice-body p {
            margin-bottom: 15px;
            text-align: justify;
        }
        
        .notice-body ul, .notice-body ol {
            margin: 15px 0 15px 30px;
        }
        
        .notice-body li {
            margin-bottom: 10px;
        }
        
        .action-required {
            background: #e3f2fd;
            border-left: 4px solid #2196f3;
            padding: 20px;
            margin: 25px 0;
            border-radius: 3px;
        }
        
        .action-required h4 {
            color: #1565c0;
            margin-bottom: 15px;
            font-size: 14px;
            text-transform: uppercase;
        }
        
        .action-required ul {
            list-style: none;
            padding-left: 0;
        }
        
        .action-required li {
            padding: 8px 0 8px 25px;
            position: relative;
        }
        
        .action-required li:before {
            content: "→";
            position: absolute;
            left: 0;
            color: #2196f3;
            font-weight: bold;
        }
        
        .deadline-box {
            background: #ffebee;
            border: 2px solid #f44336;
            padding: 20px;
            border-radius: 5px;
            text-align: center;
            margin: 30px 0;
        }
        
        .deadline-box .label {
            font-size: 12px;
            color: #c62828;
            text-transform: uppercase;
            letter-spacing: 1px;
            margin-bottom: 10px;
        }
        
        .deadline-box .date {
            font-size: 28px;
            font-weight: bold;
            color: #f44336;
        }
        
        .consequences-section {
            background: #ffebee;
            border-left: 4px solid #f44336;
            padding: 20px;
            margin: 25px 0;
            border-radius: 3px;
        }
        
        .consequences-section h4 {
            color: #c62828;
            margin-bottom: 15px;
            font-size: 14px;
            text-transform: uppercase;
        }
        
        .signature-section {
            margin-top: 50px;
            padding-top: 30px;
            border-top: 2px solid #e0e0e0;
        }
        
        .signature-blocks {
            display: grid;
            grid-template-columns: 1fr 1fr;
            gap: 30px;
            margin-top: 30px;
        }
        
        .signature-block {
            text-align: center;
        }
        
        .signature-line {
            border-top: 2px solid #333;
            margin: 50px 20px 10px 20px;
            padding-top: 10px;
        }
        
        .signature-label {
            font-weight: bold;
            color: #666;
            font-size: 11px;
            text-transform: uppercase;
            margin-bottom: 5px;
        }
        
        .footer {
            background: #f8f9fa;
            padding: 25px;
            text-align: center;
            color: #666;
            font-size: 10px;
            margin-top: 30px;
        }
        
        .footer p {
            margin: 5px 0;
        }
        
        @media print {
            body {
                padding: 20px;
            }
            
            .notice-container {
                border: 3px solid #333;
            }
        }
    </style>
</head>
<body>
    <div class="notice-container">
        <div class="notice-header">
            {{#if branding.logoUrl}}
            <div class="company-logo">
                <img src="{{branding.logoUrl}}" alt="{{branding.companyName}}">
            </div>
            {{/if}}
            <div class="company-name">{{branding.companyName}}</div>
            <div class="notice-type">{{data.noticeType}}</div>
            <div class="notice-badge">Official Notice</div>
        </div>
        
        <div class="notice-content">
            <div class="notice-meta">
                <div class="meta-item">
                    <div class="meta-label">Notice Number</div>
                    <div class="meta-value">{{data.noticeNumber}}</div>
                </div>
                <div class="meta-item">
                    <div class="meta-label">Date Issued</div>
                    <div class="meta-value">{{formatDate data.issueDate "DD MMM YYYY"}}</div>
                </div>
                {{#if data.effectiveDate}}
                <div class="meta-item">
                    <div class="meta-label">Effective Date</div>
                    <div class="meta-value">{{formatDate data.effectiveDate "DD MMM YYYY"}}</div>
                </div>
                {{/if}}
                {{#if data.property}}
                <div class="meta-item">
                    <div class="meta-label">Property</div>
                    <div class="meta-value">{{data.property.address}}</div>
                </div>
                {{/if}}
            </div>
            
            <div class="parties-section">
                <div class="party-box">
                    <div class="party-label">From</div>
                    <address>
                        <strong>{{branding.companyName}}</strong><br>
                        {{#if branding.address}}{{branding.address}}<br>{{/if}}
                        {{#if branding.city}}{{branding.city}}, {{/if}}{{#if branding.state}}{{branding.state}} {{/if}}{{#if branding.zipCode}}{{branding.zipCode}}{{/if}}<br>
                        {{#if branding.phone}}{{branding.phone}}<br>{{/if}}
                        {{#if branding.email}}{{branding.email}}{{/if}}
                    </address>
                </div>
                
                <div class="party-box">
                    <div class="party-label">To</div>
                    <address>
                        <strong>{{data.recipient.name}}</strong><br>
                        {{#if data.recipient.address}}{{data.recipient.address}}<br>{{/if}}
                        {{#if data.recipient.city}}{{data.recipient.city}}, {{/if}}{{#if data.recipient.state}}{{data.recipient.state}} {{/if}}{{#if data.recipient.zipCode}}{{data.recipient.zipCode}}{{/if}}<br>
                        {{#if data.recipient.email}}{{data.recipient.email}}<br>{{/if}}
                        {{#if data.recipient.phone}}{{data.recipient.phone}}{{/if}}
                    </address>
                </div>
            </div>
            
            {{#if data.urgent}}
            <div class="important-notice">
                <h3>Important Notice - Immediate Attention Required</h3>
                <p>This is an urgent matter that requires your immediate attention. Please read this notice carefully and take appropriate action by the specified deadline.</p>
            </div>
            {{/if}}
            
            {{#if data.subject}}
            <div style="background: #f8f9fa; padding: 20px; border-radius: 5px; margin: 25px 0; border-left: 4px solid {{branding.primaryColor}};">
                <div style="font-weight: bold; color: {{branding.primaryColor}}; font-size: 11px; text-transform: uppercase; margin-bottom: 8px;">Subject</div>
                <div style="font-size: 16px; color: #333; font-weight: 600;">{{data.subject}}</div>
            </div>
            {{/if}}
            
            <div class="notice-body">
                {{{data.body}}}
            </div>
            
            {{#if data.deadline}}
            <div class="deadline-box">
                <div class="label">Response Required By</div>
                <div class="date">{{formatDate data.deadline "DD MMM YYYY"}}</div>
            </div>
            {{/if}}
            
            {{#if data.actionRequired}}
            <div class="action-required">
                <h4>Action Required</h4>
                <ul>
                    {{#each data.actionRequired}}
                    <li>{{this}}</li>
                    {{/each}}
                </ul>
            </div>
            {{/if}}
            
            {{#if data.consequences}}
            <div class="consequences-section">
                <h4>Consequences of Non-Compliance</h4>
                <p>{{data.consequences}}</p>
            </div>
            {{/if}}
            
            {{#if data.contactInfo}}
            <div class="action-required" style="background: #e8f5e9; border-color: #4caf50;">
                <h4 style="color: #2e7d32;">Questions or Concerns?</h4>
                <p style="padding-left: 0;">{{data.contactInfo}}</p>
            </div>
            {{/if}}
            
            {{#if data.requiresSignature}}
            <div class="signature-section">
                <p style="text-align: center; margin-bottom: 20px; font-weight: 600;">Please sign below to acknowledge receipt of this notice.</p>
                
                <div class="signature-blocks">
                    <div class="signature-block">
                        <div class="signature-label">Issued By</div>
                        <div class="signature-line">
                            {{branding.companyName}}
                        </div>
                        <div style="margin-top: 10px; font-size: 11px;">Date: {{formatDate data.issueDate "DD MMM YYYY"}}</div>
                    </div>
                    
                    <div class="signature-block">
                        <div class="signature-label">Acknowledged By</div>
                        <div class="signature-line">
                            {{data.recipient.name}}
                        </div>
                        <div style="margin-top: 10px; font-size: 11px;">Date: _________________</div>
                    </div>
                </div>
            </div>
            {{/if}}
        </div>
        
        <div class="footer">
            {{#if branding.footerText}}
            <p>{{branding.footerText}}</p>
            {{/if}}
            <p><strong>{{branding.companyName}}</strong> | {{branding.phone}} | {{branding.email}}</p>
            {{#if branding.website}}
            <p>{{branding.website}}</p>
            {{/if}}
            <p style="margin-top: 10px;">This is an official notice. Please retain this document for your records.</p>
        </div>
    </div>
</body>
</html>$tpl_notice$,
    '',
    1,
    false, true, true,
    CURRENT_TIMESTAMP, CURRENT_TIMESTAMP,
    '00000000-0000-0000-0000-000000000001'
) ON CONFLICT (id) DO NOTHING;

-- Version for notice template
INSERT INTO documents_management.template_versions (
    id, template_id, version_number,
    html_template, css_content, changelog,
    status, published_at, created_at, created_by
) VALUES (
    gen_random_uuid(),
    '12345678-90ab-cdef-1234-567890abcdef',
    1,
    $tpl_notice$<!DOCTYPE html>
<html lang="{{metadata.language}}">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{data.noticeType}} - {{data.subject}}</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        
        body {
            font-family: 'Helvetica Neue', Arial, sans-serif;
            font-size: 12px;
            line-height: 1.8;
            color: #333;
            padding: 40px;
            max-width: 850px;
            margin: 0 auto;
        }
        
        .notice-container {
            border: 4px solid {{branding.primaryColor}};
            padding: 0;
            border-radius: 10px;
            overflow: hidden;
        }
        
        .notice-header {
            background: linear-gradient(135deg, {{branding.primaryColor}} 0%, {{branding.secondaryColor}} 100%);
            color: white;
            padding: 30px;
            text-align: center;
        }
        
        .company-logo {
            margin-bottom: 15px;
        }
        
        .company-logo img {
            max-height: 50px;
            filter: brightness(0) invert(1);
        }
        
        .company-name {
            font-size: 20px;
            font-weight: bold;
            margin-bottom: 20px;
        }
        
        .notice-type {
            font-size: 32px;
            font-weight: bold;
            text-transform: uppercase;
            letter-spacing: 3px;
            margin-bottom: 10px;
        }
        
        .notice-badge {
            display: inline-block;
            background: rgba(255, 255, 255, 0.2);
            padding: 8px 20px;
            border-radius: 20px;
            font-size: 11px;
            text-transform: uppercase;
            letter-spacing: 2px;
        }
        
        .notice-content {
            padding: 40px;
        }
        
        .notice-meta {
            background: #f8f9fa;
            padding: 20px;
            border-radius: 5px;
            margin-bottom: 30px;
            display: grid;
            grid-template-columns: repeat(2, 1fr);
            gap: 15px;
        }
        
        .meta-item {
            padding: 10px;
        }
        
        .meta-label {
            font-size: 10px;
            text-transform: uppercase;
            color: #666;
            font-weight: 600;
            letter-spacing: 1px;
            margin-bottom: 5px;
        }
        
        .meta-value {
            font-size: 14px;
            color: #333;
            font-weight: 600;
        }
        
        .parties-section {
            display: grid;
            grid-template-columns: 1fr 1fr;
            gap: 20px;
            margin-bottom: 30px;
        }
        
        .party-box {
            background: #f8f9fa;
            padding: 20px;
            border-radius: 5px;
            border-left: 4px solid {{branding.primaryColor}};
        }
        
        .party-label {
            font-size: 11px;
            text-transform: uppercase;
            color: {{branding.primaryColor}};
            font-weight: bold;
            letter-spacing: 1px;
            margin-bottom: 10px;
        }
        
        .party-box address {
            font-style: normal;
            line-height: 1.8;
            color: #555;
        }
        
        .important-notice {
            background: #fff3e0;
            border: 3px solid #ff9800;
            padding: 25px;
            border-radius: 5px;
            margin: 30px 0;
            position: relative;
        }
        
        .important-notice:before {
            content: "⚠";
            position: absolute;
            top: -20px;
            left: 50%;
            transform: translateX(-50%);
            background: #ff9800;
            color: white;
            width: 40px;
            height: 40px;
            border-radius: 50%;
            display: flex;
            align-items: center;
            justify-content: center;
            font-size: 24px;
        }
        
        .important-notice h3 {
            color: #e65100;
            text-align: center;
            margin-bottom: 15px;
            margin-top: 10px;
            font-size: 16px;
            text-transform: uppercase;
        }
        
        .important-notice p {
            text-align: center;
            color: #555;
            font-size: 13px;
            line-height: 1.8;
        }
        
        .notice-body {
            margin: 30px 0;
        }
        
        .notice-body h3 {
            color: {{branding.primaryColor}};
            font-size: 16px;
            margin: 25px 0 15px 0;
            padding-bottom: 10px;
            border-bottom: 2px solid #e0e0e0;
        }
        
        .notice-body p {
            margin-bottom: 15px;
            text-align: justify;
        }
        
        .notice-body ul, .notice-body ol {
            margin: 15px 0 15px 30px;
        }
        
        .notice-body li {
            margin-bottom: 10px;
        }
        
        .action-required {
            background: #e3f2fd;
            border-left: 4px solid #2196f3;
            padding: 20px;
            margin: 25px 0;
            border-radius: 3px;
        }
        
        .action-required h4 {
            color: #1565c0;
            margin-bottom: 15px;
            font-size: 14px;
            text-transform: uppercase;
        }
        
        .action-required ul {
            list-style: none;
            padding-left: 0;
        }
        
        .action-required li {
            padding: 8px 0 8px 25px;
            position: relative;
        }
        
        .action-required li:before {
            content: "→";
            position: absolute;
            left: 0;
            color: #2196f3;
            font-weight: bold;
        }
        
        .deadline-box {
            background: #ffebee;
            border: 2px solid #f44336;
            padding: 20px;
            border-radius: 5px;
            text-align: center;
            margin: 30px 0;
        }
        
        .deadline-box .label {
            font-size: 12px;
            color: #c62828;
            text-transform: uppercase;
            letter-spacing: 1px;
            margin-bottom: 10px;
        }
        
        .deadline-box .date {
            font-size: 28px;
            font-weight: bold;
            color: #f44336;
        }
        
        .consequences-section {
            background: #ffebee;
            border-left: 4px solid #f44336;
            padding: 20px;
            margin: 25px 0;
            border-radius: 3px;
        }
        
        .consequences-section h4 {
            color: #c62828;
            margin-bottom: 15px;
            font-size: 14px;
            text-transform: uppercase;
        }
        
        .signature-section {
            margin-top: 50px;
            padding-top: 30px;
            border-top: 2px solid #e0e0e0;
        }
        
        .signature-blocks {
            display: grid;
            grid-template-columns: 1fr 1fr;
            gap: 30px;
            margin-top: 30px;
        }
        
        .signature-block {
            text-align: center;
        }
        
        .signature-line {
            border-top: 2px solid #333;
            margin: 50px 20px 10px 20px;
            padding-top: 10px;
        }
        
        .signature-label {
            font-weight: bold;
            color: #666;
            font-size: 11px;
            text-transform: uppercase;
            margin-bottom: 5px;
        }
        
        .footer {
            background: #f8f9fa;
            padding: 25px;
            text-align: center;
            color: #666;
            font-size: 10px;
            margin-top: 30px;
        }
        
        .footer p {
            margin: 5px 0;
        }
        
        @media print {
            body {
                padding: 20px;
            }
            
            .notice-container {
                border: 3px solid #333;
            }
        }
    </style>
</head>
<body>
    <div class="notice-container">
        <div class="notice-header">
            {{#if branding.logoUrl}}
            <div class="company-logo">
                <img src="{{branding.logoUrl}}" alt="{{branding.companyName}}">
            </div>
            {{/if}}
            <div class="company-name">{{branding.companyName}}</div>
            <div class="notice-type">{{data.noticeType}}</div>
            <div class="notice-badge">Official Notice</div>
        </div>
        
        <div class="notice-content">
            <div class="notice-meta">
                <div class="meta-item">
                    <div class="meta-label">Notice Number</div>
                    <div class="meta-value">{{data.noticeNumber}}</div>
                </div>
                <div class="meta-item">
                    <div class="meta-label">Date Issued</div>
                    <div class="meta-value">{{formatDate data.issueDate "DD MMM YYYY"}}</div>
                </div>
                {{#if data.effectiveDate}}
                <div class="meta-item">
                    <div class="meta-label">Effective Date</div>
                    <div class="meta-value">{{formatDate data.effectiveDate "DD MMM YYYY"}}</div>
                </div>
                {{/if}}
                {{#if data.property}}
                <div class="meta-item">
                    <div class="meta-label">Property</div>
                    <div class="meta-value">{{data.property.address}}</div>
                </div>
                {{/if}}
            </div>
            
            <div class="parties-section">
                <div class="party-box">
                    <div class="party-label">From</div>
                    <address>
                        <strong>{{branding.companyName}}</strong><br>
                        {{#if branding.address}}{{branding.address}}<br>{{/if}}
                        {{#if branding.city}}{{branding.city}}, {{/if}}{{#if branding.state}}{{branding.state}} {{/if}}{{#if branding.zipCode}}{{branding.zipCode}}{{/if}}<br>
                        {{#if branding.phone}}{{branding.phone}}<br>{{/if}}
                        {{#if branding.email}}{{branding.email}}{{/if}}
                    </address>
                </div>
                
                <div class="party-box">
                    <div class="party-label">To</div>
                    <address>
                        <strong>{{data.recipient.name}}</strong><br>
                        {{#if data.recipient.address}}{{data.recipient.address}}<br>{{/if}}
                        {{#if data.recipient.city}}{{data.recipient.city}}, {{/if}}{{#if data.recipient.state}}{{data.recipient.state}} {{/if}}{{#if data.recipient.zipCode}}{{data.recipient.zipCode}}{{/if}}<br>
                        {{#if data.recipient.email}}{{data.recipient.email}}<br>{{/if}}
                        {{#if data.recipient.phone}}{{data.recipient.phone}}{{/if}}
                    </address>
                </div>
            </div>
            
            {{#if data.urgent}}
            <div class="important-notice">
                <h3>Important Notice - Immediate Attention Required</h3>
                <p>This is an urgent matter that requires your immediate attention. Please read this notice carefully and take appropriate action by the specified deadline.</p>
            </div>
            {{/if}}
            
            {{#if data.subject}}
            <div style="background: #f8f9fa; padding: 20px; border-radius: 5px; margin: 25px 0; border-left: 4px solid {{branding.primaryColor}};">
                <div style="font-weight: bold; color: {{branding.primaryColor}}; font-size: 11px; text-transform: uppercase; margin-bottom: 8px;">Subject</div>
                <div style="font-size: 16px; color: #333; font-weight: 600;">{{data.subject}}</div>
            </div>
            {{/if}}
            
            <div class="notice-body">
                {{{data.body}}}
            </div>
            
            {{#if data.deadline}}
            <div class="deadline-box">
                <div class="label">Response Required By</div>
                <div class="date">{{formatDate data.deadline "DD MMM YYYY"}}</div>
            </div>
            {{/if}}
            
            {{#if data.actionRequired}}
            <div class="action-required">
                <h4>Action Required</h4>
                <ul>
                    {{#each data.actionRequired}}
                    <li>{{this}}</li>
                    {{/each}}
                </ul>
            </div>
            {{/if}}
            
            {{#if data.consequences}}
            <div class="consequences-section">
                <h4>Consequences of Non-Compliance</h4>
                <p>{{data.consequences}}</p>
            </div>
            {{/if}}
            
            {{#if data.contactInfo}}
            <div class="action-required" style="background: #e8f5e9; border-color: #4caf50;">
                <h4 style="color: #2e7d32;">Questions or Concerns?</h4>
                <p style="padding-left: 0;">{{data.contactInfo}}</p>
            </div>
            {{/if}}
            
            {{#if data.requiresSignature}}
            <div class="signature-section">
                <p style="text-align: center; margin-bottom: 20px; font-weight: 600;">Please sign below to acknowledge receipt of this notice.</p>
                
                <div class="signature-blocks">
                    <div class="signature-block">
                        <div class="signature-label">Issued By</div>
                        <div class="signature-line">
                            {{branding.companyName}}
                        </div>
                        <div style="margin-top: 10px; font-size: 11px;">Date: {{formatDate data.issueDate "DD MMM YYYY"}}</div>
                    </div>
                    
                    <div class="signature-block">
                        <div class="signature-label">Acknowledged By</div>
                        <div class="signature-line">
                            {{data.recipient.name}}
                        </div>
                        <div style="margin-top: 10px; font-size: 11px;">Date: _________________</div>
                    </div>
                </div>
            </div>
            {{/if}}
        </div>
        
        <div class="footer">
            {{#if branding.footerText}}
            <p>{{branding.footerText}}</p>
            {{/if}}
            <p><strong>{{branding.companyName}}</strong> | {{branding.phone}} | {{branding.email}}</p>
            {{#if branding.website}}
            <p>{{branding.website}}</p>
            {{/if}}
            <p style="margin-top: 10px;">This is an official notice. Please retain this document for your records.</p>
        </div>
    </div>
</body>
</html>$tpl_notice$,
    '',
    'Initial template version seeded from database migration',
    'published',
    CURRENT_TIMESTAMP, CURRENT_TIMESTAMP,
    '00000000-0000-0000-0000-000000000001'
) ON CONFLICT (template_id, version_number) DO NOTHING;

-- Template: Default Work Order Template (work_order)
INSERT INTO documents_management.templates (
    id, tenant_id, name, document_type, description,
    html_template, css_content, version_number,
    is_default, is_active, is_system_template,
    created_at, updated_at, created_by
) VALUES (
    'abcdef12-3456-7890-abcd-ef1234567890',
    '00000000-0000-0000-0000-000000000001',
    'Default Work Order Template',
    'work_order',
    'System default maintenance work order template',
    $tpl_workorder$<!DOCTYPE html>
<html lang="{{metadata.language}}">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Work Order {{data.workOrderNumber}}</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        
        body {
            font-family: 'Helvetica Neue', Arial, sans-serif;
            font-size: 12px;
            line-height: 1.6;
            color: #333;
            padding: 30px;
        }
        
        .header {
            display: flex;
            justify-content: space-between;
            align-items: flex-start;
            margin-bottom: 30px;
            padding-bottom: 20px;
            border-bottom: 3px solid {{branding.primaryColor}};
        }
        
        .company-info {
            flex: 1;
        }
        
        .company-logo img {
            max-height: 60px;
            margin-bottom: 10px;
        }
        
        .company-name {
            font-size: 20px;
            font-weight: bold;
            color: {{branding.primaryColor}};
            margin-bottom: 8px;
        }
        
        .company-details {
            color: #666;
            font-size: 11px;
            line-height: 1.8;
        }
        
        .work-order-title {
            text-align: right;
            flex: 1;
        }
        
        .work-order-title h1 {
            font-size: 32px;
            color: {{branding.primaryColor}};
            margin-bottom: 5px;
        }
        
        .work-order-number {
            font-size: 16px;
            color: #666;
            font-weight: 600;
        }
        
        .status-badge {
            display: inline-block;
            padding: 6px 15px;
            border-radius: 20px;
            font-size: 11px;
            font-weight: bold;
            text-transform: uppercase;
            margin-top: 10px;
        }
        
        .status-pending {
            background: #fff3e0;
            color: #e65100;
        }
        
        .status-in-progress {
            background: #e3f2fd;
            color: #1565c0;
        }
        
        .status-completed {
            background: #e8f5e9;
            color: #2e7d32;
        }
        
        .info-grid {
            display: grid;
            grid-template-columns: repeat(3, 1fr);
            gap: 20px;
            margin-bottom: 30px;
        }
        
        .info-box {
            background: #f8f9fa;
            padding: 15px;
            border-radius: 5px;
            border-left: 4px solid {{branding.primaryColor}};
        }
        
        .info-label {
            font-size: 10px;
            text-transform: uppercase;
            color: #666;
            font-weight: 600;
            letter-spacing: 1px;
            margin-bottom: 5px;
        }
        
        .info-value {
            font-size: 14px;
            color: #333;
            font-weight: 600;
        }
        
        .priority-high {
            border-left-color: #f44336;
        }
        
        .priority-medium {
            border-left-color: #ff9800;
        }
        
        .priority-low {
            border-left-color: #4caf50;
        }
        
        .details-section {
            display: grid;
            grid-template-columns: 1fr 1fr;
            gap: 20px;
            margin-bottom: 30px;
        }
        
        .detail-box {
            background: #f8f9fa;
            padding: 20px;
            border-radius: 5px;
        }
        
        .detail-box h3 {
            font-size: 14px;
            color: {{branding.primaryColor}};
            margin-bottom: 15px;
            text-transform: uppercase;
            letter-spacing: 1px;
        }
        
        .detail-box address {
            font-style: normal;
            line-height: 1.8;
            color: #555;
        }
        
        .work-description {
            background: white;
            border: 2px solid #e0e0e0;
            padding: 25px;
            border-radius: 5px;
            margin-bottom: 25px;
        }
        
        .work-description h3 {
            font-size: 16px;
            color: {{branding.primaryColor}};
            margin-bottom: 15px;
            padding-bottom: 10px;
            border-bottom: 2px solid #e0e0e0;
        }
        
        .work-description p {
            line-height: 1.8;
            color: #555;
            margin-bottom: 10px;
        }
        
        .tasks-section {
            margin-bottom: 25px;
        }
        
        .tasks-section h3 {
            font-size: 16px;
            color: {{branding.primaryColor}};
            margin-bottom: 15px;
            padding-bottom: 10px;
            border-bottom: 2px solid #e0e0e0;
        }
        
        .tasks-list {
            list-style: none;
            padding: 0;
        }
        
        .task-item {
            background: #f8f9fa;
            padding: 15px;
            margin-bottom: 10px;
            border-radius: 5px;
            border-left: 4px solid #e0e0e0;
            display: flex;
            align-items: center;
        }
        
        .task-checkbox {
            width: 20px;
            height: 20px;
            border: 2px solid {{branding.primaryColor}};
            border-radius: 3px;
            margin-right: 15px;
            flex-shrink: 0;
        }
        
        .task-content {
            flex: 1;
        }
        
        .task-title {
            font-weight: 600;
            color: #333;
            margin-bottom: 3px;
        }
        
        .task-notes {
            font-size: 11px;
            color: #888;
        }
        
        .materials-section {
            margin-bottom: 25px;
        }
        
        .materials-table {
            width: 100%;
            border-collapse: collapse;
            background: white;
        }
        
        .materials-table thead {
            background: {{branding.primaryColor}};
            color: white;
        }
        
        .materials-table th {
            padding: 12px;
            text-align: left;
            font-weight: 600;
            font-size: 11px;
            text-transform: uppercase;
        }
        
        .materials-table td {
            padding: 12px;
            border-bottom: 1px solid #e0e0e0;
        }
        
        .materials-table tbody tr:hover {
            background: #f8f9fa;
        }
        
        .notes-section {
            background: #fffbea;
            border-left: 4px solid #ffa500;
            padding: 20px;
            border-radius: 5px;
            margin-bottom: 25px;
        }
        
        .notes-section h4 {
            color: #e65100;
            margin-bottom: 10px;
            font-size: 13px;
            text-transform: uppercase;
        }
        
        .completion-section {
            background: #f8f9fa;
            padding: 25px;
            border-radius: 5px;
            border: 2px dashed #e0e0e0;
            margin-top: 30px;
        }
        
        .completion-section h3 {
            font-size: 16px;
            color: {{branding.primaryColor}};
            margin-bottom: 20px;
            text-align: center;
            text-transform: uppercase;
        }
        
        .signature-grid {
            display: grid;
            grid-template-columns: repeat(2, 1fr);
            gap: 30px;
            margin-top: 30px;
        }
        
        .signature-box {
            background: white;
            padding: 20px;
            border-radius: 5px;
            border: 1px solid #e0e0e0;
        }
        
        .signature-label {
            font-size: 11px;
            text-transform: uppercase;
            color: #666;
            font-weight: 600;
            margin-bottom: 10px;
        }
        
        .signature-line {
            border-top: 2px solid #333;
            margin: 40px 0 10px 0;
            padding-top: 10px;
        }
        
        .footer {
            text-align: center;
            padding-top: 20px;
            margin-top: 30px;
            border-top: 2px solid #e0e0e0;
            color: #888;
            font-size: 10px;
        }
        
        @media print {
            body {
                padding: 15px;
            }
        }
    </style>
</head>
<body>
    <div class="header">
        <div class="company-info">
            {{#if branding.logoUrl}}
            <div class="company-logo">
                <img src="{{branding.logoUrl}}" alt="{{branding.companyName}}">
            </div>
            {{/if}}
            <div class="company-name">{{branding.companyName}}</div>
            <div class="company-details">
                {{#if branding.address}}{{branding.address}}<br>{{/if}}
                {{#if branding.city}}{{branding.city}}, {{/if}}{{#if branding.state}}{{branding.state}} {{/if}}{{#if branding.zipCode}}{{branding.zipCode}}{{/if}}<br>
                {{#if branding.phone}}Phone: {{branding.phone}}<br>{{/if}}
                {{#if branding.email}}Email: {{branding.email}}{{/if}}
            </div>
        </div>
        
        <div class="work-order-title">
            <h1>WORK ORDER</h1>
            <div class="work-order-number">{{data.workOrderNumber}}</div>
            <span class="status-badge status-{{lowerCase data.status}}">{{data.status}}</span>
        </div>
    </div>
    
    <div class="info-grid">
        <div class="info-box">
            <div class="info-label">Created Date</div>
            <div class="info-value">{{formatDate data.createdDate "DD MMM YYYY"}}</div>
        </div>
        <div class="info-box">
            <div class="info-label">Scheduled Date</div>
            <div class="info-value">{{formatDate data.scheduledDate "DD MMM YYYY"}}</div>
        </div>
        <div class="info-box priority-{{lowerCase data.priority}}">
            <div class="info-label">Priority</div>
            <div class="info-value">{{upperCase data.priority}}</div>
        </div>
        {{#if data.assignedTo}}
        <div class="info-box">
            <div class="info-label">Assigned To</div>
            <div class="info-value">{{data.assignedTo}}</div>
        </div>
        {{/if}}
        {{#if data.category}}
        <div class="info-box">
            <div class="info-label">Category</div>
            <div class="info-value">{{data.category}}</div>
        </div>
        {{/if}}
        {{#if data.estimatedHours}}
        <div class="info-box">
            <div class="info-label">Estimated Hours</div>
            <div class="info-value">{{data.estimatedHours}} hrs</div>
        </div>
        {{/if}}
    </div>
    
    <div class="details-section">
        <div class="detail-box">
            <h3>Property Information</h3>
            <address>
                <strong>{{data.property.address}}</strong><br>
                {{#if data.property.unit}}Unit: {{data.property.unit}}<br>{{/if}}
                {{data.property.city}}, {{data.property.state}} {{data.property.zipCode}}<br>
                {{#if data.property.accessInstructions}}
                <br><strong>Access Instructions:</strong><br>
                {{data.property.accessInstructions}}
                {{/if}}
            </address>
        </div>
        
        <div class="detail-box">
            <h3>Requested By</h3>
            <address>
                <strong>{{data.requestedBy.name}}</strong><br>
                {{#if data.requestedBy.email}}Email: {{data.requestedBy.email}}<br>{{/if}}
                {{#if data.requestedBy.phone}}Phone: {{data.requestedBy.phone}}<br>{{/if}}
                {{#if data.requestedBy.preferredContact}}Preferred Contact: {{data.requestedBy.preferredContact}}{{/if}}
            </address>
        </div>
    </div>
    
    <div class="work-description">
        <h3>Work Description</h3>
        <p><strong>Issue/Request:</strong> {{data.title}}</p>
        {{#if data.description}}
        <p>{{data.description}}</p>
        {{/if}}
    </div>
    
    {{#if data.tasks}}
    <div class="tasks-section">
        <h3>Tasks to Complete</h3>
        <ul class="tasks-list">
            {{#each data.tasks}}
            <li class="task-item">
                <div class="task-checkbox"></div>
                <div class="task-content">
                    <div class="task-title">{{this.title}}</div>
                    {{#if this.notes}}
                    <div class="task-notes">{{this.notes}}</div>
                    {{/if}}
                </div>
            </li>
            {{/each}}
        </ul>
    </div>
    {{/if}}
    
    {{#if data.materials}}
    <div class="materials-section">
        <h3 style="font-size: 16px; color: {{branding.primaryColor}}; margin-bottom: 15px; padding-bottom: 10px; border-bottom: 2px solid #e0e0e0;">Materials/Parts Required</h3>
        <table class="materials-table">
            <thead>
                <tr>
                    <th>Item</th>
                    <th>Quantity</th>
                    <th>Part Number</th>
                    <th style="text-align: right;">Est. Cost</th>
                </tr>
            </thead>
            <tbody>
                {{#each data.materials}}
                <tr>
                    <td>{{this.name}}</td>
                    <td>{{this.quantity}}</td>
                    <td>{{this.partNumber}}</td>
                    <td style="text-align: right;">{{formatCurrency this.estimatedCost}}</td>
                </tr>
                {{/each}}
            </tbody>
        </table>
    </div>
    {{/if}}
    
    {{#if data.notes}}
    <div class="notes-section">
        <h4>Additional Notes</h4>
        <p>{{data.notes}}</p>
    </div>
    {{/if}}
    
    <div class="completion-section">
        <h3>Work Completion Details</h3>
        
        <div style="margin-bottom: 20px;">
            <label style="display: block; font-weight: 600; margin-bottom: 10px;">Work Completed:</label>
            <div style="border: 1px solid #e0e0e0; min-height: 100px; padding: 10px; background: white; border-radius: 3px;">
                
            </div>
        </div>
        
        <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 20px; margin-bottom: 20px;">
            <div>
                <label style="display: block; font-weight: 600; margin-bottom: 10px;">Start Time:</label>
                <div style="border: 1px solid #e0e0e0; padding: 10px; background: white; border-radius: 3px;">
                    _____________________
                </div>
            </div>
            <div>
                <label style="display: block; font-weight: 600; margin-bottom: 10px;">End Time:</label>
                <div style="border: 1px solid #e0e0e0; padding: 10px; background: white; border-radius: 3px;">
                    _____________________
                </div>
            </div>
        </div>
        
        <div class="signature-grid">
            <div class="signature-box">
                <div class="signature-label">Technician Signature</div>
                <div class="signature-line">
                    {{#if data.assignedTo}}{{data.assignedTo}}{{/if}}
                </div>
                <div style="margin-top: 10px; font-size: 11px;">Date: _________________</div>
            </div>
            
            <div class="signature-box">
                <div class="signature-label">Customer Signature</div>
                <div class="signature-line">
                    {{data.requestedBy.name}}
                </div>
                <div style="margin-top: 10px; font-size: 11px;">Date: _________________</div>
            </div>
        </div>
    </div>
    
    <div class="footer">
        {{#if branding.footerText}}
        <p>{{branding.footerText}}</p>
        {{/if}}
        <p>{{branding.companyName}} | {{branding.phone}} | {{branding.email}}</p>
        {{#if branding.website}}
        <p>{{branding.website}}</p>
        {{/if}}
    </div>
</body>
</html>$tpl_workorder$,
    '',
    1,
    false, true, true,
    CURRENT_TIMESTAMP, CURRENT_TIMESTAMP,
    '00000000-0000-0000-0000-000000000001'
) ON CONFLICT (id) DO NOTHING;

-- Version for work_order template
INSERT INTO documents_management.template_versions (
    id, template_id, version_number,
    html_template, css_content, changelog,
    status, published_at, created_at, created_by
) VALUES (
    gen_random_uuid(),
    'abcdef12-3456-7890-abcd-ef1234567890',
    1,
    $tpl_workorder$<!DOCTYPE html>
<html lang="{{metadata.language}}">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Work Order {{data.workOrderNumber}}</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        
        body {
            font-family: 'Helvetica Neue', Arial, sans-serif;
            font-size: 12px;
            line-height: 1.6;
            color: #333;
            padding: 30px;
        }
        
        .header {
            display: flex;
            justify-content: space-between;
            align-items: flex-start;
            margin-bottom: 30px;
            padding-bottom: 20px;
            border-bottom: 3px solid {{branding.primaryColor}};
        }
        
        .company-info {
            flex: 1;
        }
        
        .company-logo img {
            max-height: 60px;
            margin-bottom: 10px;
        }
        
        .company-name {
            font-size: 20px;
            font-weight: bold;
            color: {{branding.primaryColor}};
            margin-bottom: 8px;
        }
        
        .company-details {
            color: #666;
            font-size: 11px;
            line-height: 1.8;
        }
        
        .work-order-title {
            text-align: right;
            flex: 1;
        }
        
        .work-order-title h1 {
            font-size: 32px;
            color: {{branding.primaryColor}};
            margin-bottom: 5px;
        }
        
        .work-order-number {
            font-size: 16px;
            color: #666;
            font-weight: 600;
        }
        
        .status-badge {
            display: inline-block;
            padding: 6px 15px;
            border-radius: 20px;
            font-size: 11px;
            font-weight: bold;
            text-transform: uppercase;
            margin-top: 10px;
        }
        
        .status-pending {
            background: #fff3e0;
            color: #e65100;
        }
        
        .status-in-progress {
            background: #e3f2fd;
            color: #1565c0;
        }
        
        .status-completed {
            background: #e8f5e9;
            color: #2e7d32;
        }
        
        .info-grid {
            display: grid;
            grid-template-columns: repeat(3, 1fr);
            gap: 20px;
            margin-bottom: 30px;
        }
        
        .info-box {
            background: #f8f9fa;
            padding: 15px;
            border-radius: 5px;
            border-left: 4px solid {{branding.primaryColor}};
        }
        
        .info-label {
            font-size: 10px;
            text-transform: uppercase;
            color: #666;
            font-weight: 600;
            letter-spacing: 1px;
            margin-bottom: 5px;
        }
        
        .info-value {
            font-size: 14px;
            color: #333;
            font-weight: 600;
        }
        
        .priority-high {
            border-left-color: #f44336;
        }
        
        .priority-medium {
            border-left-color: #ff9800;
        }
        
        .priority-low {
            border-left-color: #4caf50;
        }
        
        .details-section {
            display: grid;
            grid-template-columns: 1fr 1fr;
            gap: 20px;
            margin-bottom: 30px;
        }
        
        .detail-box {
            background: #f8f9fa;
            padding: 20px;
            border-radius: 5px;
        }
        
        .detail-box h3 {
            font-size: 14px;
            color: {{branding.primaryColor}};
            margin-bottom: 15px;
            text-transform: uppercase;
            letter-spacing: 1px;
        }
        
        .detail-box address {
            font-style: normal;
            line-height: 1.8;
            color: #555;
        }
        
        .work-description {
            background: white;
            border: 2px solid #e0e0e0;
            padding: 25px;
            border-radius: 5px;
            margin-bottom: 25px;
        }
        
        .work-description h3 {
            font-size: 16px;
            color: {{branding.primaryColor}};
            margin-bottom: 15px;
            padding-bottom: 10px;
            border-bottom: 2px solid #e0e0e0;
        }
        
        .work-description p {
            line-height: 1.8;
            color: #555;
            margin-bottom: 10px;
        }
        
        .tasks-section {
            margin-bottom: 25px;
        }
        
        .tasks-section h3 {
            font-size: 16px;
            color: {{branding.primaryColor}};
            margin-bottom: 15px;
            padding-bottom: 10px;
            border-bottom: 2px solid #e0e0e0;
        }
        
        .tasks-list {
            list-style: none;
            padding: 0;
        }
        
        .task-item {
            background: #f8f9fa;
            padding: 15px;
            margin-bottom: 10px;
            border-radius: 5px;
            border-left: 4px solid #e0e0e0;
            display: flex;
            align-items: center;
        }
        
        .task-checkbox {
            width: 20px;
            height: 20px;
            border: 2px solid {{branding.primaryColor}};
            border-radius: 3px;
            margin-right: 15px;
            flex-shrink: 0;
        }
        
        .task-content {
            flex: 1;
        }
        
        .task-title {
            font-weight: 600;
            color: #333;
            margin-bottom: 3px;
        }
        
        .task-notes {
            font-size: 11px;
            color: #888;
        }
        
        .materials-section {
            margin-bottom: 25px;
        }
        
        .materials-table {
            width: 100%;
            border-collapse: collapse;
            background: white;
        }
        
        .materials-table thead {
            background: {{branding.primaryColor}};
            color: white;
        }
        
        .materials-table th {
            padding: 12px;
            text-align: left;
            font-weight: 600;
            font-size: 11px;
            text-transform: uppercase;
        }
        
        .materials-table td {
            padding: 12px;
            border-bottom: 1px solid #e0e0e0;
        }
        
        .materials-table tbody tr:hover {
            background: #f8f9fa;
        }
        
        .notes-section {
            background: #fffbea;
            border-left: 4px solid #ffa500;
            padding: 20px;
            border-radius: 5px;
            margin-bottom: 25px;
        }
        
        .notes-section h4 {
            color: #e65100;
            margin-bottom: 10px;
            font-size: 13px;
            text-transform: uppercase;
        }
        
        .completion-section {
            background: #f8f9fa;
            padding: 25px;
            border-radius: 5px;
            border: 2px dashed #e0e0e0;
            margin-top: 30px;
        }
        
        .completion-section h3 {
            font-size: 16px;
            color: {{branding.primaryColor}};
            margin-bottom: 20px;
            text-align: center;
            text-transform: uppercase;
        }
        
        .signature-grid {
            display: grid;
            grid-template-columns: repeat(2, 1fr);
            gap: 30px;
            margin-top: 30px;
        }
        
        .signature-box {
            background: white;
            padding: 20px;
            border-radius: 5px;
            border: 1px solid #e0e0e0;
        }
        
        .signature-label {
            font-size: 11px;
            text-transform: uppercase;
            color: #666;
            font-weight: 600;
            margin-bottom: 10px;
        }
        
        .signature-line {
            border-top: 2px solid #333;
            margin: 40px 0 10px 0;
            padding-top: 10px;
        }
        
        .footer {
            text-align: center;
            padding-top: 20px;
            margin-top: 30px;
            border-top: 2px solid #e0e0e0;
            color: #888;
            font-size: 10px;
        }
        
        @media print {
            body {
                padding: 15px;
            }
        }
    </style>
</head>
<body>
    <div class="header">
        <div class="company-info">
            {{#if branding.logoUrl}}
            <div class="company-logo">
                <img src="{{branding.logoUrl}}" alt="{{branding.companyName}}">
            </div>
            {{/if}}
            <div class="company-name">{{branding.companyName}}</div>
            <div class="company-details">
                {{#if branding.address}}{{branding.address}}<br>{{/if}}
                {{#if branding.city}}{{branding.city}}, {{/if}}{{#if branding.state}}{{branding.state}} {{/if}}{{#if branding.zipCode}}{{branding.zipCode}}{{/if}}<br>
                {{#if branding.phone}}Phone: {{branding.phone}}<br>{{/if}}
                {{#if branding.email}}Email: {{branding.email}}{{/if}}
            </div>
        </div>
        
        <div class="work-order-title">
            <h1>WORK ORDER</h1>
            <div class="work-order-number">{{data.workOrderNumber}}</div>
            <span class="status-badge status-{{lowerCase data.status}}">{{data.status}}</span>
        </div>
    </div>
    
    <div class="info-grid">
        <div class="info-box">
            <div class="info-label">Created Date</div>
            <div class="info-value">{{formatDate data.createdDate "DD MMM YYYY"}}</div>
        </div>
        <div class="info-box">
            <div class="info-label">Scheduled Date</div>
            <div class="info-value">{{formatDate data.scheduledDate "DD MMM YYYY"}}</div>
        </div>
        <div class="info-box priority-{{lowerCase data.priority}}">
            <div class="info-label">Priority</div>
            <div class="info-value">{{upperCase data.priority}}</div>
        </div>
        {{#if data.assignedTo}}
        <div class="info-box">
            <div class="info-label">Assigned To</div>
            <div class="info-value">{{data.assignedTo}}</div>
        </div>
        {{/if}}
        {{#if data.category}}
        <div class="info-box">
            <div class="info-label">Category</div>
            <div class="info-value">{{data.category}}</div>
        </div>
        {{/if}}
        {{#if data.estimatedHours}}
        <div class="info-box">
            <div class="info-label">Estimated Hours</div>
            <div class="info-value">{{data.estimatedHours}} hrs</div>
        </div>
        {{/if}}
    </div>
    
    <div class="details-section">
        <div class="detail-box">
            <h3>Property Information</h3>
            <address>
                <strong>{{data.property.address}}</strong><br>
                {{#if data.property.unit}}Unit: {{data.property.unit}}<br>{{/if}}
                {{data.property.city}}, {{data.property.state}} {{data.property.zipCode}}<br>
                {{#if data.property.accessInstructions}}
                <br><strong>Access Instructions:</strong><br>
                {{data.property.accessInstructions}}
                {{/if}}
            </address>
        </div>
        
        <div class="detail-box">
            <h3>Requested By</h3>
            <address>
                <strong>{{data.requestedBy.name}}</strong><br>
                {{#if data.requestedBy.email}}Email: {{data.requestedBy.email}}<br>{{/if}}
                {{#if data.requestedBy.phone}}Phone: {{data.requestedBy.phone}}<br>{{/if}}
                {{#if data.requestedBy.preferredContact}}Preferred Contact: {{data.requestedBy.preferredContact}}{{/if}}
            </address>
        </div>
    </div>
    
    <div class="work-description">
        <h3>Work Description</h3>
        <p><strong>Issue/Request:</strong> {{data.title}}</p>
        {{#if data.description}}
        <p>{{data.description}}</p>
        {{/if}}
    </div>
    
    {{#if data.tasks}}
    <div class="tasks-section">
        <h3>Tasks to Complete</h3>
        <ul class="tasks-list">
            {{#each data.tasks}}
            <li class="task-item">
                <div class="task-checkbox"></div>
                <div class="task-content">
                    <div class="task-title">{{this.title}}</div>
                    {{#if this.notes}}
                    <div class="task-notes">{{this.notes}}</div>
                    {{/if}}
                </div>
            </li>
            {{/each}}
        </ul>
    </div>
    {{/if}}
    
    {{#if data.materials}}
    <div class="materials-section">
        <h3 style="font-size: 16px; color: {{branding.primaryColor}}; margin-bottom: 15px; padding-bottom: 10px; border-bottom: 2px solid #e0e0e0;">Materials/Parts Required</h3>
        <table class="materials-table">
            <thead>
                <tr>
                    <th>Item</th>
                    <th>Quantity</th>
                    <th>Part Number</th>
                    <th style="text-align: right;">Est. Cost</th>
                </tr>
            </thead>
            <tbody>
                {{#each data.materials}}
                <tr>
                    <td>{{this.name}}</td>
                    <td>{{this.quantity}}</td>
                    <td>{{this.partNumber}}</td>
                    <td style="text-align: right;">{{formatCurrency this.estimatedCost}}</td>
                </tr>
                {{/each}}
            </tbody>
        </table>
    </div>
    {{/if}}
    
    {{#if data.notes}}
    <div class="notes-section">
        <h4>Additional Notes</h4>
        <p>{{data.notes}}</p>
    </div>
    {{/if}}
    
    <div class="completion-section">
        <h3>Work Completion Details</h3>
        
        <div style="margin-bottom: 20px;">
            <label style="display: block; font-weight: 600; margin-bottom: 10px;">Work Completed:</label>
            <div style="border: 1px solid #e0e0e0; min-height: 100px; padding: 10px; background: white; border-radius: 3px;">
                
            </div>
        </div>
        
        <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 20px; margin-bottom: 20px;">
            <div>
                <label style="display: block; font-weight: 600; margin-bottom: 10px;">Start Time:</label>
                <div style="border: 1px solid #e0e0e0; padding: 10px; background: white; border-radius: 3px;">
                    _____________________
                </div>
            </div>
            <div>
                <label style="display: block; font-weight: 600; margin-bottom: 10px;">End Time:</label>
                <div style="border: 1px solid #e0e0e0; padding: 10px; background: white; border-radius: 3px;">
                    _____________________
                </div>
            </div>
        </div>
        
        <div class="signature-grid">
            <div class="signature-box">
                <div class="signature-label">Technician Signature</div>
                <div class="signature-line">
                    {{#if data.assignedTo}}{{data.assignedTo}}{{/if}}
                </div>
                <div style="margin-top: 10px; font-size: 11px;">Date: _________________</div>
            </div>
            
            <div class="signature-box">
                <div class="signature-label">Customer Signature</div>
                <div class="signature-line">
                    {{data.requestedBy.name}}
                </div>
                <div style="margin-top: 10px; font-size: 11px;">Date: _________________</div>
            </div>
        </div>
    </div>
    
    <div class="footer">
        {{#if branding.footerText}}
        <p>{{branding.footerText}}</p>
        {{/if}}
        <p>{{branding.companyName}} | {{branding.phone}} | {{branding.email}}</p>
        {{#if branding.website}}
        <p>{{branding.website}}</p>
        {{/if}}
    </div>
</body>
</html>$tpl_workorder$,
    '',
    'Initial template version seeded from database migration',
    'published',
    CURRENT_TIMESTAMP, CURRENT_TIMESTAMP,
    '00000000-0000-0000-0000-000000000001'
) ON CONFLICT (template_id, version_number) DO NOTHING;

-- Template: Default Inspection Template (inspection)
INSERT INTO documents_management.templates (
    id, tenant_id, name, document_type, description,
    html_template, css_content, version_number,
    is_default, is_active, is_system_template,
    created_at, updated_at, created_by
) VALUES (
    'fedcba98-7654-3210-fedc-ba9876543210',
    '00000000-0000-0000-0000-000000000001',
    'Default Inspection Template',
    'inspection',
    'System default property inspection report template',
    $tpl_inspection$<!DOCTYPE html>
<html lang="{{metadata.language}}">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Inspection Report {{data.inspectionNumber}}</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        
        body {
            font-family: 'Helvetica Neue', Arial, sans-serif;
            font-size: 11px;
            line-height: 1.6;
            color: #333;
            padding: 30px;
        }
        
        .header {
            display: flex;
            justify-content: space-between;
            margin-bottom: 30px;
            padding-bottom: 20px;
            border-bottom: 3px solid {{branding.primaryColor}};
        }
        
        .company-logo img { max-height: 60px; margin-bottom: 10px; }
        
        .company-name {
            font-size: 20px;
            font-weight: bold;
            color: {{branding.primaryColor}};
            margin-bottom: 8px;
        }
        
        .inspection-title h1 {
            font-size: 32px;
            color: {{branding.primaryColor}};
            margin-bottom: 5px;
            text-align: right;
        }
        
        .inspection-type {
            text-align: right;
            font-size: 14px;
            color: #666;
            font-weight: 600;
        }
        
        .info-grid {
            display: grid;
            grid-template-columns: repeat(4, 1fr);
            gap: 15px;
            margin-bottom: 25px;
        }
        
        .info-box {
            background: #f8f9fa;
            padding: 12px;
            border-radius: 5px;
            border-left: 4px solid {{branding.primaryColor}};
        }
        
        .info-label {
            font-size: 9px;
            text-transform: uppercase;
            color: #666;
            font-weight: 600;
            margin-bottom: 5px;
        }
        
        .info-value {
            font-size: 13px;
            color: #333;
            font-weight: 600;
        }
        
        .property-section {
            background: #e8f5e9;
            padding: 20px;
            border-radius: 5px;
            margin-bottom: 25px;
            border-left: 4px solid #4caf50;
        }
        
        .property-section h3 {
            font-size: 14px;
            color: #2e7d32;
            margin-bottom: 10px;
            text-transform: uppercase;
        }
        
        .inspection-areas {
            margin-bottom: 25px;
        }
        
        .area-section {
            background: white;
            border: 2px solid #e0e0e0;
            border-radius: 5px;
            margin-bottom: 20px;
            overflow: hidden;
        }
        
        .area-header {
            background: {{branding.primaryColor}};
            color: white;
            padding: 15px;
            font-size: 14px;
            font-weight: bold;
            text-transform: uppercase;
        }
        
        .area-content {
            padding: 20px;
        }
        
        .inspection-items {
            list-style: none;
            padding: 0;
        }
        
        .inspection-item {
            padding: 15px;
            border-bottom: 1px solid #f0f0f0;
            display: grid;
            grid-template-columns: 3fr 1fr 2fr;
            gap: 15px;
            align-items: center;
        }
        
        .inspection-item:last-child { border-bottom: none; }
        
        .item-name {
            font-weight: 600;
            color: #333;
        }
        
        .item-condition {
            display: inline-block;
            padding: 5px 12px;
            border-radius: 15px;
            font-size: 10px;
            font-weight: bold;
            text-transform: uppercase;
            text-align: center;
        }
        
        .condition-excellent {
            background: #e8f5e9;
            color: #2e7d32;
        }
        
        .condition-good {
            background: #e3f2fd;
            color: #1565c0;
        }
        
        .condition-fair {
            background: #fff3e0;
            color: #e65100;
        }
        
        .condition-poor {
            background: #ffebee;
            color: #c62828;
        }
        
        .item-notes {
            color: #666;
            font-size: 10px;
        }
        
        .summary-section {
            background: #f8f9fa;
            padding: 25px;
            border-radius: 5px;
            margin: 25px 0;
            border: 2px solid #e0e0e0;
        }
        
        .summary-section h3 {
            font-size: 16px;
            color: {{branding.primaryColor}};
            margin-bottom: 15px;
            text-transform: uppercase;
        }
        
        .summary-grid {
            display: grid;
            grid-template-columns: repeat(3, 1fr);
            gap: 20px;
            margin-top: 15px;
        }
        
        .summary-item {
            text-align: center;
            padding: 15px;
            background: white;
            border-radius: 5px;
        }
        
        .summary-count {
            font-size: 32px;
            font-weight: bold;
            margin-bottom: 5px;
        }
        
        .summary-label {
            font-size: 11px;
            color: #666;
            text-transform: uppercase;
        }
        
        .recommendations {
            background: #fff3e0;
            border-left: 4px solid #ff9800;
            padding: 20px;
            border-radius: 5px;
            margin-bottom: 25px;
        }
        
        .recommendations h4 {
            color: #e65100;
            margin-bottom: 15px;
            font-size: 13px;
            text-transform: uppercase;
        }
        
        .recommendations ul {
            list-style: none;
            padding-left: 0;
        }
        
        .recommendations li {
            padding: 8px 0 8px 25px;
            position: relative;
        }
        
        .recommendations li:before {
            content: "!";
            position: absolute;
            left: 0;
            width: 18px;
            height: 18px;
            background: #ff9800;
            color: white;
            border-radius: 50%;
            text-align: center;
            line-height: 18px;
            font-weight: bold;
            font-size: 12px;
        }
        
        .signatures-section {
            margin-top: 40px;
            padding-top: 30px;
            border-top: 2px solid #e0e0e0;
        }
        
        .signature-blocks {
            display: grid;
            grid-template-columns: 1fr 1fr;
            gap: 30px;
            margin-top: 25px;
        }
        
        .signature-box {
            background: #f8f9fa;
            padding: 20px;
            border-radius: 5px;
            border: 1px solid #e0e0e0;
        }
        
        .signature-label {
            font-size: 11px;
            text-transform: uppercase;
            color: #666;
            font-weight: 600;
            margin-bottom: 10px;
        }
        
        .signature-line {
            border-top: 2px solid #333;
            margin: 40px 0 10px 0;
            padding-top: 10px;
        }
        
        .footer {
            text-align: center;
            padding-top: 20px;
            margin-top: 30px;
            border-top: 2px solid #e0e0e0;
            color: #888;
            font-size: 10px;
        }
        
        @media print {
            body { padding: 15px; }
            .area-section { page-break-inside: avoid; }
        }
    </style>
</head>
<body>
    <div class="header">
        <div>
            {{#if branding.logoUrl}}
            <div class="company-logo">
                <img src="{{branding.logoUrl}}" alt="{{branding.companyName}}">
            </div>
            {{/if}}
            <div class="company-name">{{branding.companyName}}</div>
            <div style="color: #666; font-size: 10px;">{{branding.address}}, {{branding.city}}, {{branding.state}}</div>
        </div>
        
        <div class="inspection-title">
            <h1>INSPECTION</h1>
            <div class="inspection-type">{{data.inspectionType}}</div>
        </div>
    </div>
    
    <div class="info-grid">
        <div class="info-box">
            <div class="info-label">Report Number</div>
            <div class="info-value">{{data.inspectionNumber}}</div>
        </div>
        <div class="info-box">
            <div class="info-label">Inspection Date</div>
            <div class="info-value">{{formatDate data.inspectionDate "DD MMM YYYY"}}</div>
        </div>
        <div class="info-box">
            <div class="info-label">Inspector</div>
            <div class="info-value">{{data.inspector}}</div>
        </div>
        <div class="info-box">
            <div class="info-label">Status</div>
            <div class="info-value">{{upperCase data.status}}</div>
        </div>
    </div>
    
    <div class="property-section">
        <h3>Property Information</h3>
        <div style="line-height: 1.8;">
            <strong>{{data.property.address}}</strong><br>
            {{#if data.property.unit}}Unit: {{data.property.unit}}<br>{{/if}}
            {{data.property.city}}, {{data.property.state}} {{data.property.zipCode}}
            {{#if data.property.tenant}}
            <br><br><strong>Tenant:</strong> {{data.property.tenant}}
            {{/if}}
        </div>
    </div>
    
    <div class="inspection-areas">
        {{#each data.areas}}
        <div class="area-section">
            <div class="area-header">{{this.name}}</div>
            <div class="area-content">
                <ul class="inspection-items">
                    {{#each this.items}}
                    <li class="inspection-item">
                        <div class="item-name">{{this.name}}</div>
                        <div>
                            <span class="item-condition condition-{{lowerCase this.condition}}">{{this.condition}}</span>
                        </div>
                        <div class="item-notes">
                            {{#if this.notes}}{{this.notes}}{{else}}No issues noted{{/if}}
                        </div>
                    </li>
                    {{/each}}
                </ul>
            </div>
        </div>
        {{/each}}
    </div>
    
    {{#if data.summary}}
    <div class="summary-section">
        <h3>Inspection Summary</h3>
        <p style="margin-bottom: 15px;">{{data.summary.overview}}</p>
        
        <div class="summary-grid">
            <div class="summary-item" style="border-left: 4px solid #4caf50;">
                <div class="summary-count" style="color: #2e7d32;">{{data.summary.excellentCount}}</div>
                <div class="summary-label">Excellent</div>
            </div>
            <div class="summary-item" style="border-left: 4px solid #2196f3;">
                <div class="summary-count" style="color: #1565c0;">{{data.summary.goodCount}}</div>
                <div class="summary-label">Good</div>
            </div>
            <div class="summary-item" style="border-left: 4px solid #ff9800;">
                <div class="summary-count" style="color: #e65100;">{{data.summary.fairCount}}</div>
                <div class="summary-label">Fair</div>
            </div>
        </div>
    </div>
    {{/if}}
    
    {{#if data.recommendations}}
    <div class="recommendations">
        <h4>Recommendations & Action Items</h4>
        <ul>
            {{#each data.recommendations}}
            <li>{{this}}</li>
            {{/each}}
        </ul>
    </div>
    {{/if}}
    
    {{#if data.notes}}
    <div style="background: #e3f2fd; border-left: 4px solid #2196f3; padding: 20px; border-radius: 5px; margin-bottom: 25px;">
        <h4 style="color: #1565c0; margin-bottom: 10px; font-size: 13px; text-transform: uppercase;">Additional Notes</h4>
        <p style="color: #555;">{{data.notes}}</p>
    </div>
    {{/if}}
    
    <div class="signatures-section">
        <h3 style="text-align: center; font-size: 16px; color: {{branding.primaryColor}}; margin-bottom: 20px; text-transform: uppercase;">Signatures</h3>
        
        <div class="signature-blocks">
            <div class="signature-box">
                <div class="signature-label">Inspector</div>
                <div class="signature-line">
                    {{data.inspector}}
                </div>
                <div style="margin-top: 10px; font-size: 10px;">Date: {{formatDate data.inspectionDate "DD MMM YYYY"}}</div>
            </div>
            
            <div class="signature-box">
                <div class="signature-label">{{#if data.property.tenant}}Tenant{{else}}Property Owner{{/if}}</div>
                <div class="signature-line">
                    {{#if data.property.tenant}}{{data.property.tenant}}{{/if}}
                </div>
                <div style="margin-top: 10px; font-size: 10px;">Date: _________________</div>
            </div>
        </div>
    </div>
    
    <div class="footer">
        <p>{{branding.companyName}} | {{branding.phone}} | {{branding.email}}</p>
        <p style="margin-top: 10px;">This inspection report is for informational purposes and represents the condition at the time of inspection.</p>
    </div>
</body>
</html>$tpl_inspection$,
    '',
    1,
    false, true, true,
    CURRENT_TIMESTAMP, CURRENT_TIMESTAMP,
    '00000000-0000-0000-0000-000000000001'
) ON CONFLICT (id) DO NOTHING;

-- Version for inspection template
INSERT INTO documents_management.template_versions (
    id, template_id, version_number,
    html_template, css_content, changelog,
    status, published_at, created_at, created_by
) VALUES (
    gen_random_uuid(),
    'fedcba98-7654-3210-fedc-ba9876543210',
    1,
    $tpl_inspection$<!DOCTYPE html>
<html lang="{{metadata.language}}">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Inspection Report {{data.inspectionNumber}}</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        
        body {
            font-family: 'Helvetica Neue', Arial, sans-serif;
            font-size: 11px;
            line-height: 1.6;
            color: #333;
            padding: 30px;
        }
        
        .header {
            display: flex;
            justify-content: space-between;
            margin-bottom: 30px;
            padding-bottom: 20px;
            border-bottom: 3px solid {{branding.primaryColor}};
        }
        
        .company-logo img { max-height: 60px; margin-bottom: 10px; }
        
        .company-name {
            font-size: 20px;
            font-weight: bold;
            color: {{branding.primaryColor}};
            margin-bottom: 8px;
        }
        
        .inspection-title h1 {
            font-size: 32px;
            color: {{branding.primaryColor}};
            margin-bottom: 5px;
            text-align: right;
        }
        
        .inspection-type {
            text-align: right;
            font-size: 14px;
            color: #666;
            font-weight: 600;
        }
        
        .info-grid {
            display: grid;
            grid-template-columns: repeat(4, 1fr);
            gap: 15px;
            margin-bottom: 25px;
        }
        
        .info-box {
            background: #f8f9fa;
            padding: 12px;
            border-radius: 5px;
            border-left: 4px solid {{branding.primaryColor}};
        }
        
        .info-label {
            font-size: 9px;
            text-transform: uppercase;
            color: #666;
            font-weight: 600;
            margin-bottom: 5px;
        }
        
        .info-value {
            font-size: 13px;
            color: #333;
            font-weight: 600;
        }
        
        .property-section {
            background: #e8f5e9;
            padding: 20px;
            border-radius: 5px;
            margin-bottom: 25px;
            border-left: 4px solid #4caf50;
        }
        
        .property-section h3 {
            font-size: 14px;
            color: #2e7d32;
            margin-bottom: 10px;
            text-transform: uppercase;
        }
        
        .inspection-areas {
            margin-bottom: 25px;
        }
        
        .area-section {
            background: white;
            border: 2px solid #e0e0e0;
            border-radius: 5px;
            margin-bottom: 20px;
            overflow: hidden;
        }
        
        .area-header {
            background: {{branding.primaryColor}};
            color: white;
            padding: 15px;
            font-size: 14px;
            font-weight: bold;
            text-transform: uppercase;
        }
        
        .area-content {
            padding: 20px;
        }
        
        .inspection-items {
            list-style: none;
            padding: 0;
        }
        
        .inspection-item {
            padding: 15px;
            border-bottom: 1px solid #f0f0f0;
            display: grid;
            grid-template-columns: 3fr 1fr 2fr;
            gap: 15px;
            align-items: center;
        }
        
        .inspection-item:last-child { border-bottom: none; }
        
        .item-name {
            font-weight: 600;
            color: #333;
        }
        
        .item-condition {
            display: inline-block;
            padding: 5px 12px;
            border-radius: 15px;
            font-size: 10px;
            font-weight: bold;
            text-transform: uppercase;
            text-align: center;
        }
        
        .condition-excellent {
            background: #e8f5e9;
            color: #2e7d32;
        }
        
        .condition-good {
            background: #e3f2fd;
            color: #1565c0;
        }
        
        .condition-fair {
            background: #fff3e0;
            color: #e65100;
        }
        
        .condition-poor {
            background: #ffebee;
            color: #c62828;
        }
        
        .item-notes {
            color: #666;
            font-size: 10px;
        }
        
        .summary-section {
            background: #f8f9fa;
            padding: 25px;
            border-radius: 5px;
            margin: 25px 0;
            border: 2px solid #e0e0e0;
        }
        
        .summary-section h3 {
            font-size: 16px;
            color: {{branding.primaryColor}};
            margin-bottom: 15px;
            text-transform: uppercase;
        }
        
        .summary-grid {
            display: grid;
            grid-template-columns: repeat(3, 1fr);
            gap: 20px;
            margin-top: 15px;
        }
        
        .summary-item {
            text-align: center;
            padding: 15px;
            background: white;
            border-radius: 5px;
        }
        
        .summary-count {
            font-size: 32px;
            font-weight: bold;
            margin-bottom: 5px;
        }
        
        .summary-label {
            font-size: 11px;
            color: #666;
            text-transform: uppercase;
        }
        
        .recommendations {
            background: #fff3e0;
            border-left: 4px solid #ff9800;
            padding: 20px;
            border-radius: 5px;
            margin-bottom: 25px;
        }
        
        .recommendations h4 {
            color: #e65100;
            margin-bottom: 15px;
            font-size: 13px;
            text-transform: uppercase;
        }
        
        .recommendations ul {
            list-style: none;
            padding-left: 0;
        }
        
        .recommendations li {
            padding: 8px 0 8px 25px;
            position: relative;
        }
        
        .recommendations li:before {
            content: "!";
            position: absolute;
            left: 0;
            width: 18px;
            height: 18px;
            background: #ff9800;
            color: white;
            border-radius: 50%;
            text-align: center;
            line-height: 18px;
            font-weight: bold;
            font-size: 12px;
        }
        
        .signatures-section {
            margin-top: 40px;
            padding-top: 30px;
            border-top: 2px solid #e0e0e0;
        }
        
        .signature-blocks {
            display: grid;
            grid-template-columns: 1fr 1fr;
            gap: 30px;
            margin-top: 25px;
        }
        
        .signature-box {
            background: #f8f9fa;
            padding: 20px;
            border-radius: 5px;
            border: 1px solid #e0e0e0;
        }
        
        .signature-label {
            font-size: 11px;
            text-transform: uppercase;
            color: #666;
            font-weight: 600;
            margin-bottom: 10px;
        }
        
        .signature-line {
            border-top: 2px solid #333;
            margin: 40px 0 10px 0;
            padding-top: 10px;
        }
        
        .footer {
            text-align: center;
            padding-top: 20px;
            margin-top: 30px;
            border-top: 2px solid #e0e0e0;
            color: #888;
            font-size: 10px;
        }
        
        @media print {
            body { padding: 15px; }
            .area-section { page-break-inside: avoid; }
        }
    </style>
</head>
<body>
    <div class="header">
        <div>
            {{#if branding.logoUrl}}
            <div class="company-logo">
                <img src="{{branding.logoUrl}}" alt="{{branding.companyName}}">
            </div>
            {{/if}}
            <div class="company-name">{{branding.companyName}}</div>
            <div style="color: #666; font-size: 10px;">{{branding.address}}, {{branding.city}}, {{branding.state}}</div>
        </div>
        
        <div class="inspection-title">
            <h1>INSPECTION</h1>
            <div class="inspection-type">{{data.inspectionType}}</div>
        </div>
    </div>
    
    <div class="info-grid">
        <div class="info-box">
            <div class="info-label">Report Number</div>
            <div class="info-value">{{data.inspectionNumber}}</div>
        </div>
        <div class="info-box">
            <div class="info-label">Inspection Date</div>
            <div class="info-value">{{formatDate data.inspectionDate "DD MMM YYYY"}}</div>
        </div>
        <div class="info-box">
            <div class="info-label">Inspector</div>
            <div class="info-value">{{data.inspector}}</div>
        </div>
        <div class="info-box">
            <div class="info-label">Status</div>
            <div class="info-value">{{upperCase data.status}}</div>
        </div>
    </div>
    
    <div class="property-section">
        <h3>Property Information</h3>
        <div style="line-height: 1.8;">
            <strong>{{data.property.address}}</strong><br>
            {{#if data.property.unit}}Unit: {{data.property.unit}}<br>{{/if}}
            {{data.property.city}}, {{data.property.state}} {{data.property.zipCode}}
            {{#if data.property.tenant}}
            <br><br><strong>Tenant:</strong> {{data.property.tenant}}
            {{/if}}
        </div>
    </div>
    
    <div class="inspection-areas">
        {{#each data.areas}}
        <div class="area-section">
            <div class="area-header">{{this.name}}</div>
            <div class="area-content">
                <ul class="inspection-items">
                    {{#each this.items}}
                    <li class="inspection-item">
                        <div class="item-name">{{this.name}}</div>
                        <div>
                            <span class="item-condition condition-{{lowerCase this.condition}}">{{this.condition}}</span>
                        </div>
                        <div class="item-notes">
                            {{#if this.notes}}{{this.notes}}{{else}}No issues noted{{/if}}
                        </div>
                    </li>
                    {{/each}}
                </ul>
            </div>
        </div>
        {{/each}}
    </div>
    
    {{#if data.summary}}
    <div class="summary-section">
        <h3>Inspection Summary</h3>
        <p style="margin-bottom: 15px;">{{data.summary.overview}}</p>
        
        <div class="summary-grid">
            <div class="summary-item" style="border-left: 4px solid #4caf50;">
                <div class="summary-count" style="color: #2e7d32;">{{data.summary.excellentCount}}</div>
                <div class="summary-label">Excellent</div>
            </div>
            <div class="summary-item" style="border-left: 4px solid #2196f3;">
                <div class="summary-count" style="color: #1565c0;">{{data.summary.goodCount}}</div>
                <div class="summary-label">Good</div>
            </div>
            <div class="summary-item" style="border-left: 4px solid #ff9800;">
                <div class="summary-count" style="color: #e65100;">{{data.summary.fairCount}}</div>
                <div class="summary-label">Fair</div>
            </div>
        </div>
    </div>
    {{/if}}
    
    {{#if data.recommendations}}
    <div class="recommendations">
        <h4>Recommendations & Action Items</h4>
        <ul>
            {{#each data.recommendations}}
            <li>{{this}}</li>
            {{/each}}
        </ul>
    </div>
    {{/if}}
    
    {{#if data.notes}}
    <div style="background: #e3f2fd; border-left: 4px solid #2196f3; padding: 20px; border-radius: 5px; margin-bottom: 25px;">
        <h4 style="color: #1565c0; margin-bottom: 10px; font-size: 13px; text-transform: uppercase;">Additional Notes</h4>
        <p style="color: #555;">{{data.notes}}</p>
    </div>
    {{/if}}
    
    <div class="signatures-section">
        <h3 style="text-align: center; font-size: 16px; color: {{branding.primaryColor}}; margin-bottom: 20px; text-transform: uppercase;">Signatures</h3>
        
        <div class="signature-blocks">
            <div class="signature-box">
                <div class="signature-label">Inspector</div>
                <div class="signature-line">
                    {{data.inspector}}
                </div>
                <div style="margin-top: 10px; font-size: 10px;">Date: {{formatDate data.inspectionDate "DD MMM YYYY"}}</div>
            </div>
            
            <div class="signature-box">
                <div class="signature-label">{{#if data.property.tenant}}Tenant{{else}}Property Owner{{/if}}</div>
                <div class="signature-line">
                    {{#if data.property.tenant}}{{data.property.tenant}}{{/if}}
                </div>
                <div style="margin-top: 10px; font-size: 10px;">Date: _________________</div>
            </div>
        </div>
    </div>
    
    <div class="footer">
        <p>{{branding.companyName}} | {{branding.phone}} | {{branding.email}}</p>
        <p style="margin-top: 10px;">This inspection report is for informational purposes and represents the condition at the time of inspection.</p>
    </div>
</body>
</html>$tpl_inspection$,
    '',
    'Initial template version seeded from database migration',
    'published',
    CURRENT_TIMESTAMP, CURRENT_TIMESTAMP,
    '00000000-0000-0000-0000-000000000001'
) ON CONFLICT (template_id, version_number) DO NOTHING;

-- Template: Default Report Template (report)
INSERT INTO documents_management.templates (
    id, tenant_id, name, document_type, description,
    html_template, css_content, version_number,
    is_default, is_active, is_system_template,
    created_at, updated_at, created_by
) VALUES (
    '9c8b7a6d-5e4f-3a2b-1c0d-efab12345678',
    '00000000-0000-0000-0000-000000000001',
    'Default Report Template',
    'report',
    'System default business report template',
    $tpl_report$<!DOCTYPE html>
<html lang="{{metadata.language}}">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{data.reportTitle}}</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        
        body {
            font-family: 'Helvetica Neue', Arial, sans-serif;
            font-size: 12px;
            line-height: 1.6;
            color: #333;
            padding: 40px;
        }
        
        .cover-page {
            text-align: center;
            padding: 100px 40px;
            background: linear-gradient(135deg, {{branding.primaryColor}} 0%, {{branding.secondaryColor}} 100%);
            color: white;
            border-radius: 10px;
            margin-bottom: 40px;
        }
        
        .company-logo img {
            max-height: 80px;
            margin-bottom: 30px;
            filter: brightness(0) invert(1);
        }
        
        .report-title {
            font-size: 42px;
            font-weight: bold;
            margin-bottom: 20px;
            text-transform: uppercase;
            letter-spacing: 2px;
        }
        
        .report-subtitle {
            font-size: 18px;
            opacity: 0.9;
            margin-bottom: 40px;
        }
        
        .report-meta {
            font-size: 14px;
            opacity: 0.8;
        }
        
        .executive-summary {
            background: #f8f9fa;
            padding: 30px;
            border-radius: 10px;
            margin-bottom: 30px;
            border-left: 5px solid {{branding.primaryColor}};
        }
        
        .executive-summary h2 {
            font-size: 24px;
            color: {{branding.primaryColor}};
            margin-bottom: 20px;
            text-transform: uppercase;
        }
        
        .executive-summary p {
            font-size: 13px;
            line-height: 1.8;
            color: #555;
            margin-bottom: 15px;
        }
        
        .key-metrics {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
            gap: 20px;
            margin: 30px 0;
        }
        
        .metric-card {
            background: white;
            padding: 25px;
            border-radius: 10px;
            text-align: center;
            border: 2px solid #e0e0e0;
            transition: transform 0.2s;
        }
        
        .metric-card:hover {
            transform: translateY(-5px);
            box-shadow: 0 5px 15px rgba(0,0,0,0.1);
        }
        
        .metric-value {
            font-size: 36px;
            font-weight: bold;
            color: {{branding.primaryColor}};
            margin-bottom: 8px;
        }
        
        .metric-label {
            font-size: 12px;
            color: #666;
            text-transform: uppercase;
            letter-spacing: 1px;
        }
        
        .metric-change {
            font-size: 11px;
            margin-top: 8px;
        }
        
        .metric-change.positive {
            color: #4caf50;
        }
        
        .metric-change.negative {
            color: #f44336;
        }
        
        .section {
            margin-bottom: 40px;
            page-break-inside: avoid;
        }
        
        .section-header {
            background: {{branding.primaryColor}};
            color: white;
            padding: 15px 25px;
            border-radius: 5px;
            margin-bottom: 20px;
        }
        
        .section-header h2 {
            font-size: 20px;
            text-transform: uppercase;
            letter-spacing: 1px;
        }
        
        .section-content {
            padding: 0 25px;
        }
        
        .section-content p {
            margin-bottom: 15px;
            text-align: justify;
        }
        
        .section-content h3 {
            font-size: 16px;
            color: {{branding.primaryColor}};
            margin: 25px 0 15px 0;
            padding-bottom: 8px;
            border-bottom: 2px solid #e0e0e0;
        }
        
        .data-table {
            width: 100%;
            border-collapse: collapse;
            margin: 20px 0;
            background: white;
            box-shadow: 0 2px 5px rgba(0,0,0,0.05);
        }
        
        .data-table thead {
            background: {{branding.primaryColor}};
            color: white;
        }
        
        .data-table th {
            padding: 15px;
            text-align: left;
            font-weight: 600;
            text-transform: uppercase;
            font-size: 11px;
            letter-spacing: 0.5px;
        }
        
        .data-table td {
            padding: 12px 15px;
            border-bottom: 1px solid #e0e0e0;
        }
        
        .data-table tbody tr:hover {
            background: #f8f9fa;
        }
        
        .data-table tbody tr:last-child td {
            border-bottom: none;
        }
        
        .highlight-box {
            background: #fff3e0;
            border-left: 5px solid #ff9800;
            padding: 20px;
            margin: 20px 0;
            border-radius: 5px;
        }
        
        .highlight-box h4 {
            color: #e65100;
            margin-bottom: 10px;
            font-size: 14px;
            text-transform: uppercase;
        }
        
        .chart-placeholder {
            background: #f8f9fa;
            border: 2px dashed #e0e0e0;
            padding: 60px;
            text-align: center;
            margin: 20px 0;
            border-radius: 5px;
            color: #999;
        }
        
        .conclusions {
            background: linear-gradient(135deg, #e8f5e9 0%, #c8e6c9 100%);
            padding: 30px;
            border-radius: 10px;
            margin: 30px 0;
            border-left: 5px solid #4caf50;
        }
        
        .conclusions h2 {
            font-size: 22px;
            color: #2e7d32;
            margin-bottom: 20px;
            text-transform: uppercase;
        }
        
        .conclusions ul {
            list-style: none;
            padding: 0;
        }
        
        .conclusions li {
            padding: 10px 0 10px 30px;
            position: relative;
            color: #555;
            line-height: 1.8;
        }
        
        .conclusions li:before {
            content: "✓";
            position: absolute;
            left: 0;
            color: #4caf50;
            font-weight: bold;
            font-size: 16px;
        }
        
        .appendix {
            margin-top: 50px;
            padding-top: 30px;
            border-top: 3px solid #e0e0e0;
        }
        
        .appendix h2 {
            font-size: 20px;
            color: {{branding.primaryColor}};
            margin-bottom: 20px;
            text-transform: uppercase;
        }
        
        .footer {
            text-align: center;
            padding-top: 30px;
            margin-top: 50px;
            border-top: 2px solid #e0e0e0;
            color: #888;
            font-size: 10px;
        }
        
        @media print {
            body { padding: 20px; }
            .section { page-break-inside: avoid; }
            .cover-page { page-break-after: always; }
        }
    </style>
</head>
<body>
    <div class="cover-page">
        {{#if branding.logoUrl}}
        <div class="company-logo">
            <img src="{{branding.logoUrl}}" alt="{{branding.companyName}}">
        </div>
        {{/if}}
        <h1 class="report-title">{{data.reportTitle}}</h1>
        {{#if data.reportSubtitle}}
        <div class="report-subtitle">{{data.reportSubtitle}}</div>
        {{/if}}
        <div class="report-meta">
            {{#if data.reportPeriod}}{{data.reportPeriod}}<br>{{/if}}
            Generated on {{formatDate data.reportDate "DD MMM YYYY"}}<br>
            <strong>{{branding.companyName}}</strong>
        </div>
    </div>
    
    {{#if data.executiveSummary}}
    <div class="executive-summary">
        <h2>Executive Summary</h2>
        {{{data.executiveSummary}}}
    </div>
    {{/if}}
    
    {{#if data.keyMetrics}}
    <div class="key-metrics">
        {{#each data.keyMetrics}}
        <div class="metric-card">
            <div class="metric-value">{{this.value}}</div>
            <div class="metric-label">{{this.label}}</div>
            {{#if this.change}}
            <div class="metric-change {{#if (gt this.change 0)}}positive{{else}}negative{{/if}}">
                {{#if (gt this.change 0)}}▲{{else}}▼{{/if}} {{this.change}}%
            </div>
            {{/if}}
        </div>
        {{/each}}
    </div>
    {{/if}}
    
    {{#each data.sections}}
    <div class="section">
        <div class="section-header">
            <h2>{{this.title}}</h2>
        </div>
        <div class="section-content">
            {{{this.content}}}
            
            {{#if this.table}}
            <table class="data-table">
                <thead>
                    <tr>
                        {{#each this.table.headers}}
                        <th>{{this}}</th>
                        {{/each}}
                    </tr>
                </thead>
                <tbody>
                    {{#each this.table.rows}}
                    <tr>
                        {{#each this}}
                        <td>{{this}}</td>
                        {{/each}}
                    </tr>
                    {{/each}}
                </tbody>
            </table>
            {{/if}}
            
            {{#if this.highlight}}
            <div class="highlight-box">
                <h4>Key Insight</h4>
                <p>{{this.highlight}}</p>
            </div>
            {{/if}}
        </div>
    </div>
    {{/each}}
    
    {{#if data.conclusions}}
    <div class="conclusions">
        <h2>Conclusions & Recommendations</h2>
        <ul>
            {{#each data.conclusions}}
            <li>{{this}}</li>
            {{/each}}
        </ul>
    </div>
    {{/if}}
    
    {{#if data.appendix}}
    <div class="appendix">
        <h2>Appendix</h2>
        {{{data.appendix}}}
    </div>
    {{/if}}
    
    <div class="footer">
        <p><strong>{{branding.companyName}}</strong></p>
        <p>{{branding.address}}, {{branding.city}}, {{branding.state}} {{branding.zipCode}}</p>
        <p>{{branding.phone}} | {{branding.email}}</p>
        {{#if branding.website}}<p>{{branding.website}}</p>{{/if}}
    <p style="margin-top: 15px;">Report generated on {{formatDate data.reportDate "DD MMM YYYY"}}</p>
        {{#if branding.footerText}}<p>{{branding.footerText}}</p>{{/if}}
    </div>
</body>
</html>$tpl_report$,
    '',
    1,
    false, true, true,
    CURRENT_TIMESTAMP, CURRENT_TIMESTAMP,
    '00000000-0000-0000-0000-000000000001'
) ON CONFLICT (id) DO NOTHING;

-- Version for report template
INSERT INTO documents_management.template_versions (
    id, template_id, version_number,
    html_template, css_content, changelog,
    status, published_at, created_at, created_by
) VALUES (
    gen_random_uuid(),
    '9c8b7a6d-5e4f-3a2b-1c0d-efab12345678',
    1,
    $tpl_report$<!DOCTYPE html>
<html lang="{{metadata.language}}">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{data.reportTitle}}</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        
        body {
            font-family: 'Helvetica Neue', Arial, sans-serif;
            font-size: 12px;
            line-height: 1.6;
            color: #333;
            padding: 40px;
        }
        
        .cover-page {
            text-align: center;
            padding: 100px 40px;
            background: linear-gradient(135deg, {{branding.primaryColor}} 0%, {{branding.secondaryColor}} 100%);
            color: white;
            border-radius: 10px;
            margin-bottom: 40px;
        }
        
        .company-logo img {
            max-height: 80px;
            margin-bottom: 30px;
            filter: brightness(0) invert(1);
        }
        
        .report-title {
            font-size: 42px;
            font-weight: bold;
            margin-bottom: 20px;
            text-transform: uppercase;
            letter-spacing: 2px;
        }
        
        .report-subtitle {
            font-size: 18px;
            opacity: 0.9;
            margin-bottom: 40px;
        }
        
        .report-meta {
            font-size: 14px;
            opacity: 0.8;
        }
        
        .executive-summary {
            background: #f8f9fa;
            padding: 30px;
            border-radius: 10px;
            margin-bottom: 30px;
            border-left: 5px solid {{branding.primaryColor}};
        }
        
        .executive-summary h2 {
            font-size: 24px;
            color: {{branding.primaryColor}};
            margin-bottom: 20px;
            text-transform: uppercase;
        }
        
        .executive-summary p {
            font-size: 13px;
            line-height: 1.8;
            color: #555;
            margin-bottom: 15px;
        }
        
        .key-metrics {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
            gap: 20px;
            margin: 30px 0;
        }
        
        .metric-card {
            background: white;
            padding: 25px;
            border-radius: 10px;
            text-align: center;
            border: 2px solid #e0e0e0;
            transition: transform 0.2s;
        }
        
        .metric-card:hover {
            transform: translateY(-5px);
            box-shadow: 0 5px 15px rgba(0,0,0,0.1);
        }
        
        .metric-value {
            font-size: 36px;
            font-weight: bold;
            color: {{branding.primaryColor}};
            margin-bottom: 8px;
        }
        
        .metric-label {
            font-size: 12px;
            color: #666;
            text-transform: uppercase;
            letter-spacing: 1px;
        }
        
        .metric-change {
            font-size: 11px;
            margin-top: 8px;
        }
        
        .metric-change.positive {
            color: #4caf50;
        }
        
        .metric-change.negative {
            color: #f44336;
        }
        
        .section {
            margin-bottom: 40px;
            page-break-inside: avoid;
        }
        
        .section-header {
            background: {{branding.primaryColor}};
            color: white;
            padding: 15px 25px;
            border-radius: 5px;
            margin-bottom: 20px;
        }
        
        .section-header h2 {
            font-size: 20px;
            text-transform: uppercase;
            letter-spacing: 1px;
        }
        
        .section-content {
            padding: 0 25px;
        }
        
        .section-content p {
            margin-bottom: 15px;
            text-align: justify;
        }
        
        .section-content h3 {
            font-size: 16px;
            color: {{branding.primaryColor}};
            margin: 25px 0 15px 0;
            padding-bottom: 8px;
            border-bottom: 2px solid #e0e0e0;
        }
        
        .data-table {
            width: 100%;
            border-collapse: collapse;
            margin: 20px 0;
            background: white;
            box-shadow: 0 2px 5px rgba(0,0,0,0.05);
        }
        
        .data-table thead {
            background: {{branding.primaryColor}};
            color: white;
        }
        
        .data-table th {
            padding: 15px;
            text-align: left;
            font-weight: 600;
            text-transform: uppercase;
            font-size: 11px;
            letter-spacing: 0.5px;
        }
        
        .data-table td {
            padding: 12px 15px;
            border-bottom: 1px solid #e0e0e0;
        }
        
        .data-table tbody tr:hover {
            background: #f8f9fa;
        }
        
        .data-table tbody tr:last-child td {
            border-bottom: none;
        }
        
        .highlight-box {
            background: #fff3e0;
            border-left: 5px solid #ff9800;
            padding: 20px;
            margin: 20px 0;
            border-radius: 5px;
        }
        
        .highlight-box h4 {
            color: #e65100;
            margin-bottom: 10px;
            font-size: 14px;
            text-transform: uppercase;
        }
        
        .chart-placeholder {
            background: #f8f9fa;
            border: 2px dashed #e0e0e0;
            padding: 60px;
            text-align: center;
            margin: 20px 0;
            border-radius: 5px;
            color: #999;
        }
        
        .conclusions {
            background: linear-gradient(135deg, #e8f5e9 0%, #c8e6c9 100%);
            padding: 30px;
            border-radius: 10px;
            margin: 30px 0;
            border-left: 5px solid #4caf50;
        }
        
        .conclusions h2 {
            font-size: 22px;
            color: #2e7d32;
            margin-bottom: 20px;
            text-transform: uppercase;
        }
        
        .conclusions ul {
            list-style: none;
            padding: 0;
        }
        
        .conclusions li {
            padding: 10px 0 10px 30px;
            position: relative;
            color: #555;
            line-height: 1.8;
        }
        
        .conclusions li:before {
            content: "✓";
            position: absolute;
            left: 0;
            color: #4caf50;
            font-weight: bold;
            font-size: 16px;
        }
        
        .appendix {
            margin-top: 50px;
            padding-top: 30px;
            border-top: 3px solid #e0e0e0;
        }
        
        .appendix h2 {
            font-size: 20px;
            color: {{branding.primaryColor}};
            margin-bottom: 20px;
            text-transform: uppercase;
        }
        
        .footer {
            text-align: center;
            padding-top: 30px;
            margin-top: 50px;
            border-top: 2px solid #e0e0e0;
            color: #888;
            font-size: 10px;
        }
        
        @media print {
            body { padding: 20px; }
            .section { page-break-inside: avoid; }
            .cover-page { page-break-after: always; }
        }
    </style>
</head>
<body>
    <div class="cover-page">
        {{#if branding.logoUrl}}
        <div class="company-logo">
            <img src="{{branding.logoUrl}}" alt="{{branding.companyName}}">
        </div>
        {{/if}}
        <h1 class="report-title">{{data.reportTitle}}</h1>
        {{#if data.reportSubtitle}}
        <div class="report-subtitle">{{data.reportSubtitle}}</div>
        {{/if}}
        <div class="report-meta">
            {{#if data.reportPeriod}}{{data.reportPeriod}}<br>{{/if}}
            Generated on {{formatDate data.reportDate "DD MMM YYYY"}}<br>
            <strong>{{branding.companyName}}</strong>
        </div>
    </div>
    
    {{#if data.executiveSummary}}
    <div class="executive-summary">
        <h2>Executive Summary</h2>
        {{{data.executiveSummary}}}
    </div>
    {{/if}}
    
    {{#if data.keyMetrics}}
    <div class="key-metrics">
        {{#each data.keyMetrics}}
        <div class="metric-card">
            <div class="metric-value">{{this.value}}</div>
            <div class="metric-label">{{this.label}}</div>
            {{#if this.change}}
            <div class="metric-change {{#if (gt this.change 0)}}positive{{else}}negative{{/if}}">
                {{#if (gt this.change 0)}}▲{{else}}▼{{/if}} {{this.change}}%
            </div>
            {{/if}}
        </div>
        {{/each}}
    </div>
    {{/if}}
    
    {{#each data.sections}}
    <div class="section">
        <div class="section-header">
            <h2>{{this.title}}</h2>
        </div>
        <div class="section-content">
            {{{this.content}}}
            
            {{#if this.table}}
            <table class="data-table">
                <thead>
                    <tr>
                        {{#each this.table.headers}}
                        <th>{{this}}</th>
                        {{/each}}
                    </tr>
                </thead>
                <tbody>
                    {{#each this.table.rows}}
                    <tr>
                        {{#each this}}
                        <td>{{this}}</td>
                        {{/each}}
                    </tr>
                    {{/each}}
                </tbody>
            </table>
            {{/if}}
            
            {{#if this.highlight}}
            <div class="highlight-box">
                <h4>Key Insight</h4>
                <p>{{this.highlight}}</p>
            </div>
            {{/if}}
        </div>
    </div>
    {{/each}}
    
    {{#if data.conclusions}}
    <div class="conclusions">
        <h2>Conclusions & Recommendations</h2>
        <ul>
            {{#each data.conclusions}}
            <li>{{this}}</li>
            {{/each}}
        </ul>
    </div>
    {{/if}}
    
    {{#if data.appendix}}
    <div class="appendix">
        <h2>Appendix</h2>
        {{{data.appendix}}}
    </div>
    {{/if}}
    
    <div class="footer">
        <p><strong>{{branding.companyName}}</strong></p>
        <p>{{branding.address}}, {{branding.city}}, {{branding.state}} {{branding.zipCode}}</p>
        <p>{{branding.phone}} | {{branding.email}}</p>
        {{#if branding.website}}<p>{{branding.website}}</p>{{/if}}
    <p style="margin-top: 15px;">Report generated on {{formatDate data.reportDate "DD MMM YYYY"}}</p>
        {{#if branding.footerText}}<p>{{branding.footerText}}</p>{{/if}}
    </div>
</body>
</html>$tpl_report$,
    '',
    'Initial template version seeded from database migration',
    'published',
    CURRENT_TIMESTAMP, CURRENT_TIMESTAMP,
    '00000000-0000-0000-0000-000000000001'
) ON CONFLICT (template_id, version_number) DO NOTHING;

-- Template: Default Contract Template (contract)
INSERT INTO documents_management.templates (
    id, tenant_id, name, document_type, description,
    html_template, css_content, version_number,
    is_default, is_active, is_system_template,
    created_at, updated_at, created_by
) VALUES (
    '89abcdef-0123-4567-89ab-cdef01234567',
    '00000000-0000-0000-0000-000000000001',
    'Default Contract Template',
    'contract',
    'System default service contract template',
    $tpl_contract$<!DOCTYPE html>
<html lang="{{metadata.language}}">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Service Contract {{data.contractNumber}}</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        
        body {
            font-family: Georgia, 'Times New Roman', serif;
            font-size: 11px;
            line-height: 1.8;
            color: #333;
            padding: 40px;
            max-width: 850px;
            margin: 0 auto;
        }
        
        .header {
            text-align: center;
            margin-bottom: 40px;
            padding-bottom: 20px;
            border-bottom: 3px double {{branding.primaryColor}};
        }
        
        .company-logo img {
            max-height: 60px;
            margin-bottom: 20px;
        }
        
        .document-title {
            font-size: 32px;
            font-weight: bold;
            color: {{branding.primaryColor}};
            margin-bottom: 10px;
            text-transform: uppercase;
            letter-spacing: 2px;
        }
        
        .contract-number {
            font-size: 14px;
            color: #666;
            margin-bottom: 10px;
        }
        
        .parties-intro {
            text-align: justify;
            margin-bottom: 30px;
            padding: 20px;
            background: #f8f9fa;
            border-radius: 5px;
            font-size: 12px;
        }
        
        .parties-section {
            background: #f8f9fa;
            padding: 25px;
            border-radius: 5px;
            margin-bottom: 30px;
            border-left: 4px solid {{branding.primaryColor}};
        }
        
        .party {
            margin-bottom: 20px;
        }
        
        .party:last-child { margin-bottom: 0; }
        
        .party-label {
            font-weight: bold;
            color: {{branding.primaryColor}};
            text-transform: uppercase;
            font-size: 12px;
            letter-spacing: 1px;
            margin-bottom: 8px;
        }
        
        .party-info {
            line-height: 2;
            color: #555;
        }
        
        .section {
            margin-bottom: 30px;
            page-break-inside: avoid;
        }
        
        .section-number {
            display: inline-block;
            width: 35px;
            height: 35px;
            background: {{branding.primaryColor}};
            color: white;
            border-radius: 50%;
            text-align: center;
            line-height: 35px;
            font-weight: bold;
            float: left;
            margin-right: 15px;
            font-size: 14px;
        }
        
        .section-title {
            font-size: 16px;
            font-weight: bold;
            color: {{branding.primaryColor}};
            margin-bottom: 15px;
            padding-top: 3px;
        }
        
        .section-content {
            clear: both;
            padding-left: 50px;
            text-align: justify;
        }
        
        .subsection {
            margin: 15px 0;
        }
        
        .subsection-title {
            font-weight: bold;
            margin-bottom: 8px;
            color: #555;
        }
        
        .terms-list {
            list-style: none;
            padding-left: 0;
        }
        
        .terms-list li {
            padding: 8px 0;
            padding-left: 25px;
            position: relative;
        }
        
        .terms-list li:before {
            content: "▸";
            position: absolute;
            left: 0;
            color: {{branding.primaryColor}};
            font-weight: bold;
        }
        
        .financial-section {
            background: #e8f5e9;
            padding: 25px;
            border-radius: 5px;
            margin: 25px 0;
            border-left: 5px solid #4caf50;
        }
        
        .financial-section h3 {
            font-size: 18px;
            color: #2e7d32;
            margin-bottom: 20px;
            text-transform: uppercase;
        }
        
        .financial-table {
            width: 100%;
            border-collapse: collapse;
            background: white;
            margin-top: 15px;
        }
        
        .financial-table th {
            background: #2e7d32;
            color: white;
            padding: 12px;
            text-align: left;
            font-weight: 600;
        }
        
        .financial-table td {
            padding: 12px;
            border-bottom: 1px solid #e0e0e0;
        }
        
        .financial-table tr:last-child td {
            border-bottom: none;
            font-weight: bold;
            background: #f1f8e9;
        }
        
        .highlight-box {
            background: #fff3e0;
            border-left: 4px solid #ff9800;
            padding: 20px;
            margin: 20px 0;
            border-radius: 5px;
        }
        
        .highlight-box h4 {
            color: #e65100;
            margin-bottom: 10px;
            font-size: 13px;
            text-transform: uppercase;
        }
        
        .important-clause {
            background: #ffebee;
            border: 2px solid #f44336;
            padding: 20px;
            margin: 20px 0;
            border-radius: 5px;
        }
        
        .important-clause h4 {
            color: #c62828;
            margin-bottom: 10px;
            font-size: 14px;
            text-transform: uppercase;
        }
        
        .signatures-section {
            margin-top: 50px;
            page-break-inside: avoid;
        }
        
        .signatures-title {
            font-size: 18px;
            color: {{branding.primaryColor}};
            margin-bottom: 30px;
            text-align: center;
            text-transform: uppercase;
            letter-spacing: 2px;
        }
        
        .agreement-text {
            text-align: center;
            margin-bottom: 30px;
            font-style: italic;
            color: #666;
        }
        
        .signature-blocks {
            display: grid;
            grid-template-columns: 1fr 1fr;
            gap: 40px;
            margin-top: 40px;
        }
        
        .signature-block {
            padding: 20px;
            border: 2px solid #e0e0e0;
            border-radius: 5px;
            background: #fafafa;
        }
        
        .signature-line {
            border-top: 2px solid #333;
            margin: 50px 0 10px 0;
            padding-top: 10px;
        }
        
        .signature-label {
            font-weight: bold;
            color: {{branding.primaryColor}};
            margin-bottom: 5px;
            font-size: 11px;
            text-transform: uppercase;
        }
        
        .signature-info {
            font-size: 10px;
            color: #666;
            margin-top: 5px;
        }
        
        .signature-date {
            margin-top: 20px;
            padding-top: 10px;
            border-top: 1px solid #e0e0e0;
        }
        
        .footer {
            margin-top: 50px;
            padding-top: 20px;
            border-top: 2px solid #e0e0e0;
            text-align: center;
            color: #888;
            font-size: 10px;
        }
        
        @media print {
            body { padding: 20px; }
            .section { page-break-inside: avoid; }
            .signatures-section { page-break-before: always; }
        }
    </style>
</head>
<body>
    <div class="header">
        {{#if branding.logoUrl}}
        <div class="company-logo">
            <img src="{{branding.logoUrl}}" alt="{{branding.companyName}}">
        </div>
        {{/if}}
        <h1 class="document-title">Service Contract</h1>
        <div class="contract-number">Contract Number: {{data.contractNumber}}</div>
    <div style="font-size: 12px; color: #666;">Effective Date: {{formatDate data.effectiveDate "DD MMM YYYY"}}</div>
    </div>
    
    <div class="parties-intro">
    This Service Contract ("Agreement") is entered into as of <strong>{{formatDate data.effectiveDate "DD MMM YYYY"}}</strong>, by and between the parties identified below. This Agreement sets forth the terms and conditions under which services will be provided.
    </div>
    
    <div class="parties-section">
        <div class="party">
            <div class="party-label">Service Provider</div>
            <div class="party-info">
                <strong>{{branding.companyName}}</strong><br>
                {{branding.address}}, {{branding.city}}, {{branding.state}} {{branding.zipCode}}<br>
                Phone: {{branding.phone}} | Email: {{branding.email}}
                {{#if branding.licenseNumber}}<br>License Number: {{branding.licenseNumber}}{{/if}}
            </div>
        </div>
        
        <div class="party">
            <div class="party-label">Client</div>
            <div class="party-info">
                <strong>{{data.client.name}}</strong><br>
                {{#if data.client.company}}{{data.client.company}}<br>{{/if}}
                {{#if data.client.address}}{{data.client.address}}, {{data.client.city}}, {{data.client.state}} {{data.client.zipCode}}<br>{{/if}}
                {{#if data.client.email}}Email: {{data.client.email}}<br>{{/if}}
                {{#if data.client.phone}}Phone: {{data.client.phone}}{{/if}}
            </div>
        </div>
    </div>
    
    <div class="section">
        <div class="section-number">1</div>
        <h2 class="section-title">Scope of Services</h2>
        <div class="section-content">
            <p>The Service Provider agrees to provide the following services to the Client:</p>
            
            {{#if data.services}}
            <ul class="terms-list">
                {{#each data.services}}
                <li><strong>{{this.name}}</strong> - {{this.description}}</li>
                {{/each}}
            </ul>
            {{else}}
            <p>{{data.serviceDescription}}</p>
            {{/if}}
        </div>
    </div>
    
    <div class="section">
        <div class="section-number">2</div>
        <h2 class="section-title">Contract Term</h2>
        <div class="section-content">
            <p>This Agreement shall commence on <strong>{{formatDate data.effectiveDate "DD MMM YYYY"}}</strong> and shall continue until <strong>{{formatDate data.expirationDate "DD MMM YYYY"}}</strong>, unless earlier terminated in accordance with the terms of this Agreement.</p>
            
            {{#if data.renewalTerms}}
            <div class="subsection">
                <div class="subsection-title">Renewal Terms:</div>
                <p>{{data.renewalTerms}}</p>
            </div>
            {{/if}}
        </div>
    </div>
    
    <div class="financial-section">
        <h3>Compensation & Payment Terms</h3>
        
        {{#if data.services}}
        <table class="financial-table">
            <thead>
                <tr>
                    <th>Service</th>
                    <th>Frequency</th>
                    <th style="text-align: right;">Amount</th>
                </tr>
            </thead>
            <tbody>
                {{#each data.services}}
                <tr>
                    <td>{{this.name}}</td>
                    <td>{{this.frequency}}</td>
                    <td style="text-align: right;">{{formatCurrency this.amount}}</td>
                </tr>
                {{/each}}
                <tr>
                    <td colspan="2"><strong>Total Contract Value</strong></td>
                    <td style="text-align: right;"><strong>{{formatCurrency data.totalAmount}}</strong></td>
                </tr>
            </tbody>
        </table>
        {{else}}
        <p style="font-size: 18px; font-weight: bold; color: #2e7d32; text-align: center;">
            Total Contract Value: {{formatCurrency data.totalAmount}}
        </p>
        {{/if}}
        
        <div class="subsection">
            <div class="subsection-title">Payment Schedule:</div>
            <ul class="terms-list">
                {{#if data.paymentSchedule}}
                {{#each data.paymentSchedule}}
                <li>{{this}}</li>
                {{/each}}
                {{else}}
                <li>Payment due {{data.paymentTerms}}</li>
                {{/if}}
            </ul>
        </div>
    </div>
    
    <div class="section">
        <div class="section-number">3</div>
        <h2 class="section-title">Responsibilities</h2>
        <div class="section-content">
            <div class="subsection">
                <div class="subsection-title">Service Provider Responsibilities:</div>
                <ul class="terms-list">
                    {{#if data.providerResponsibilities}}
                    {{#each data.providerResponsibilities}}
                    <li>{{this}}</li>
                    {{/each}}
                    {{else}}
                    <li>Perform all services in a professional and workmanlike manner</li>
                    <li>Maintain all necessary licenses and insurance</li>
                    <li>Provide services as specified in this Agreement</li>
                    {{/if}}
                </ul>
            </div>
            
            <div class="subsection">
                <div class="subsection-title">Client Responsibilities:</div>
                <ul class="terms-list">
                    {{#if data.clientResponsibilities}}
                    {{#each data.clientResponsibilities}}
                    <li>{{this}}</li>
                    {{/each}}
                    {{else}}
                    <li>Provide access to property/premises as needed</li>
                    <li>Make timely payments as specified in this Agreement</li>
                    <li>Provide accurate information necessary for service delivery</li>
                    {{/if}}
                </ul>
            </div>
        </div>
    </div>
    
    <div class="section">
        <div class="section-number">4</div>
        <h2 class="section-title">Termination</h2>
        <div class="section-content">
            <p>Either party may terminate this Agreement under the following conditions:</p>
            
            <ul class="terms-list">
                <li>By providing <strong>{{#if data.terminationNotice}}{{data.terminationNotice}}{{else}}30 days{{/if}}</strong> written notice to the other party</li>
                <li>Immediately upon material breach of this Agreement by the other party</li>
                <li>Immediately if the other party becomes insolvent or files for bankruptcy</li>
            </ul>
            
            {{#if data.terminationPenalty}}
            <div class="highlight-box">
                <h4>Early Termination Fee</h4>
                <p>{{data.terminationPenalty}}</p>
            </div>
            {{/if}}
        </div>
    </div>
    
    <div class="section">
        <div class="section-number">5</div>
        <h2 class="section-title">Warranties and Guarantees</h2>
        <div class="section-content">
            {{#if data.warranties}}
            <p>{{data.warranties}}</p>
            {{else}}
            <p>The Service Provider warrants that all services will be performed in a professional and workmanlike manner in accordance with industry standards. Any deficiencies in workmanship will be corrected at no additional charge within a reasonable time period.</p>
            {{/if}}
        </div>
    </div>
    
    <div class="section">
        <div class="section-number">6</div>
        <h2 class="section-title">Liability and Insurance</h2>
        <div class="section-content">
            <p>Service Provider maintains appropriate insurance coverage and agrees to indemnify and hold harmless the Client from any claims arising from the performance of services under this Agreement, except to the extent caused by Client's negligence or willful misconduct.</p>
            
            {{#if data.insuranceCoverage}}
            <div class="subsection">
                <div class="subsection-title">Insurance Coverage:</div>
                <ul class="terms-list">
                    {{#each data.insuranceCoverage}}
                    <li>{{this}}</li>
                    {{/each}}
                </ul>
            </div>
            {{/if}}
        </div>
    </div>
    
    {{#if data.additionalTerms}}
    <div class="section">
        <div class="section-number">7</div>
        <h2 class="section-title">Additional Terms and Conditions</h2>
        <div class="section-content">
            <ul class="terms-list">
                {{#each data.additionalTerms}}
                <li>{{this}}</li>
                {{/each}}
            </ul>
        </div>
    </div>
    {{/if}}
    
    <div class="important-clause">
        <h4>Governing Law</h4>
        <p>This Agreement shall be governed by and construed in accordance with the laws of {{#if data.governingLaw}}{{data.governingLaw}}{{else}}the State of {{branding.state}}{{/if}}, without regard to its conflict of law provisions.</p>
    </div>
    
    <div class="signatures-section">
        <h2 class="signatures-title">Agreement Signatures</h2>
        <p class="agreement-text">
            By signing below, both parties acknowledge that they have read, understood, and agree to be bound by all terms and conditions of this Service Contract.
        </p>
        
        <div class="signature-blocks">
            <div class="signature-block">
                <div class="signature-label">Service Provider</div>
                <div class="signature-line">
                    <strong>{{branding.companyName}}</strong>
                </div>
                <div class="signature-info">
                    {{branding.address}}<br>
                    {{branding.city}}, {{branding.state}} {{branding.zipCode}}
                </div>
                <div class="signature-date">
                    Date: _______________________
                </div>
            </div>
            
            <div class="signature-block">
                <div class="signature-label">Client</div>
                <div class="signature-line">
                    <strong>{{data.client.name}}</strong>
                </div>
                <div class="signature-info">
                    {{#if data.client.company}}{{data.client.company}}<br>{{/if}}
                    {{#if data.client.address}}{{data.client.address}}<br>{{/if}}
                    {{#if data.client.city}}{{data.client.city}}, {{data.client.state}} {{data.client.zipCode}}{{/if}}
                </div>
                <div class="signature-date">
                    Date: _______________________
                </div>
            </div>
        </div>
    </div>
    
    <div class="footer">
        <p>{{branding.companyName}} | {{branding.phone}} | {{branding.email}}</p>
        {{#if branding.website}}<p>{{branding.website}}</p>{{/if}}
        <p style="margin-top: 10px;">This is a legally binding contract. All parties should retain a copy for their records.</p>
        {{#if branding.footerText}}<p>{{branding.footerText}}</p>{{/if}}
    </div>
</body>
</html>$tpl_contract$,
    '',
    1,
    false, true, true,
    CURRENT_TIMESTAMP, CURRENT_TIMESTAMP,
    '00000000-0000-0000-0000-000000000001'
) ON CONFLICT (id) DO NOTHING;

-- Version for contract template
INSERT INTO documents_management.template_versions (
    id, template_id, version_number,
    html_template, css_content, changelog,
    status, published_at, created_at, created_by
) VALUES (
    gen_random_uuid(),
    '89abcdef-0123-4567-89ab-cdef01234567',
    1,
    $tpl_contract$<!DOCTYPE html>
<html lang="{{metadata.language}}">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Service Contract {{data.contractNumber}}</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        
        body {
            font-family: Georgia, 'Times New Roman', serif;
            font-size: 11px;
            line-height: 1.8;
            color: #333;
            padding: 40px;
            max-width: 850px;
            margin: 0 auto;
        }
        
        .header {
            text-align: center;
            margin-bottom: 40px;
            padding-bottom: 20px;
            border-bottom: 3px double {{branding.primaryColor}};
        }
        
        .company-logo img {
            max-height: 60px;
            margin-bottom: 20px;
        }
        
        .document-title {
            font-size: 32px;
            font-weight: bold;
            color: {{branding.primaryColor}};
            margin-bottom: 10px;
            text-transform: uppercase;
            letter-spacing: 2px;
        }
        
        .contract-number {
            font-size: 14px;
            color: #666;
            margin-bottom: 10px;
        }
        
        .parties-intro {
            text-align: justify;
            margin-bottom: 30px;
            padding: 20px;
            background: #f8f9fa;
            border-radius: 5px;
            font-size: 12px;
        }
        
        .parties-section {
            background: #f8f9fa;
            padding: 25px;
            border-radius: 5px;
            margin-bottom: 30px;
            border-left: 4px solid {{branding.primaryColor}};
        }
        
        .party {
            margin-bottom: 20px;
        }
        
        .party:last-child { margin-bottom: 0; }
        
        .party-label {
            font-weight: bold;
            color: {{branding.primaryColor}};
            text-transform: uppercase;
            font-size: 12px;
            letter-spacing: 1px;
            margin-bottom: 8px;
        }
        
        .party-info {
            line-height: 2;
            color: #555;
        }
        
        .section {
            margin-bottom: 30px;
            page-break-inside: avoid;
        }
        
        .section-number {
            display: inline-block;
            width: 35px;
            height: 35px;
            background: {{branding.primaryColor}};
            color: white;
            border-radius: 50%;
            text-align: center;
            line-height: 35px;
            font-weight: bold;
            float: left;
            margin-right: 15px;
            font-size: 14px;
        }
        
        .section-title {
            font-size: 16px;
            font-weight: bold;
            color: {{branding.primaryColor}};
            margin-bottom: 15px;
            padding-top: 3px;
        }
        
        .section-content {
            clear: both;
            padding-left: 50px;
            text-align: justify;
        }
        
        .subsection {
            margin: 15px 0;
        }
        
        .subsection-title {
            font-weight: bold;
            margin-bottom: 8px;
            color: #555;
        }
        
        .terms-list {
            list-style: none;
            padding-left: 0;
        }
        
        .terms-list li {
            padding: 8px 0;
            padding-left: 25px;
            position: relative;
        }
        
        .terms-list li:before {
            content: "▸";
            position: absolute;
            left: 0;
            color: {{branding.primaryColor}};
            font-weight: bold;
        }
        
        .financial-section {
            background: #e8f5e9;
            padding: 25px;
            border-radius: 5px;
            margin: 25px 0;
            border-left: 5px solid #4caf50;
        }
        
        .financial-section h3 {
            font-size: 18px;
            color: #2e7d32;
            margin-bottom: 20px;
            text-transform: uppercase;
        }
        
        .financial-table {
            width: 100%;
            border-collapse: collapse;
            background: white;
            margin-top: 15px;
        }
        
        .financial-table th {
            background: #2e7d32;
            color: white;
            padding: 12px;
            text-align: left;
            font-weight: 600;
        }
        
        .financial-table td {
            padding: 12px;
            border-bottom: 1px solid #e0e0e0;
        }
        
        .financial-table tr:last-child td {
            border-bottom: none;
            font-weight: bold;
            background: #f1f8e9;
        }
        
        .highlight-box {
            background: #fff3e0;
            border-left: 4px solid #ff9800;
            padding: 20px;
            margin: 20px 0;
            border-radius: 5px;
        }
        
        .highlight-box h4 {
            color: #e65100;
            margin-bottom: 10px;
            font-size: 13px;
            text-transform: uppercase;
        }
        
        .important-clause {
            background: #ffebee;
            border: 2px solid #f44336;
            padding: 20px;
            margin: 20px 0;
            border-radius: 5px;
        }
        
        .important-clause h4 {
            color: #c62828;
            margin-bottom: 10px;
            font-size: 14px;
            text-transform: uppercase;
        }
        
        .signatures-section {
            margin-top: 50px;
            page-break-inside: avoid;
        }
        
        .signatures-title {
            font-size: 18px;
            color: {{branding.primaryColor}};
            margin-bottom: 30px;
            text-align: center;
            text-transform: uppercase;
            letter-spacing: 2px;
        }
        
        .agreement-text {
            text-align: center;
            margin-bottom: 30px;
            font-style: italic;
            color: #666;
        }
        
        .signature-blocks {
            display: grid;
            grid-template-columns: 1fr 1fr;
            gap: 40px;
            margin-top: 40px;
        }
        
        .signature-block {
            padding: 20px;
            border: 2px solid #e0e0e0;
            border-radius: 5px;
            background: #fafafa;
        }
        
        .signature-line {
            border-top: 2px solid #333;
            margin: 50px 0 10px 0;
            padding-top: 10px;
        }
        
        .signature-label {
            font-weight: bold;
            color: {{branding.primaryColor}};
            margin-bottom: 5px;
            font-size: 11px;
            text-transform: uppercase;
        }
        
        .signature-info {
            font-size: 10px;
            color: #666;
            margin-top: 5px;
        }
        
        .signature-date {
            margin-top: 20px;
            padding-top: 10px;
            border-top: 1px solid #e0e0e0;
        }
        
        .footer {
            margin-top: 50px;
            padding-top: 20px;
            border-top: 2px solid #e0e0e0;
            text-align: center;
            color: #888;
            font-size: 10px;
        }
        
        @media print {
            body { padding: 20px; }
            .section { page-break-inside: avoid; }
            .signatures-section { page-break-before: always; }
        }
    </style>
</head>
<body>
    <div class="header">
        {{#if branding.logoUrl}}
        <div class="company-logo">
            <img src="{{branding.logoUrl}}" alt="{{branding.companyName}}">
        </div>
        {{/if}}
        <h1 class="document-title">Service Contract</h1>
        <div class="contract-number">Contract Number: {{data.contractNumber}}</div>
    <div style="font-size: 12px; color: #666;">Effective Date: {{formatDate data.effectiveDate "DD MMM YYYY"}}</div>
    </div>
    
    <div class="parties-intro">
    This Service Contract ("Agreement") is entered into as of <strong>{{formatDate data.effectiveDate "DD MMM YYYY"}}</strong>, by and between the parties identified below. This Agreement sets forth the terms and conditions under which services will be provided.
    </div>
    
    <div class="parties-section">
        <div class="party">
            <div class="party-label">Service Provider</div>
            <div class="party-info">
                <strong>{{branding.companyName}}</strong><br>
                {{branding.address}}, {{branding.city}}, {{branding.state}} {{branding.zipCode}}<br>
                Phone: {{branding.phone}} | Email: {{branding.email}}
                {{#if branding.licenseNumber}}<br>License Number: {{branding.licenseNumber}}{{/if}}
            </div>
        </div>
        
        <div class="party">
            <div class="party-label">Client</div>
            <div class="party-info">
                <strong>{{data.client.name}}</strong><br>
                {{#if data.client.company}}{{data.client.company}}<br>{{/if}}
                {{#if data.client.address}}{{data.client.address}}, {{data.client.city}}, {{data.client.state}} {{data.client.zipCode}}<br>{{/if}}
                {{#if data.client.email}}Email: {{data.client.email}}<br>{{/if}}
                {{#if data.client.phone}}Phone: {{data.client.phone}}{{/if}}
            </div>
        </div>
    </div>
    
    <div class="section">
        <div class="section-number">1</div>
        <h2 class="section-title">Scope of Services</h2>
        <div class="section-content">
            <p>The Service Provider agrees to provide the following services to the Client:</p>
            
            {{#if data.services}}
            <ul class="terms-list">
                {{#each data.services}}
                <li><strong>{{this.name}}</strong> - {{this.description}}</li>
                {{/each}}
            </ul>
            {{else}}
            <p>{{data.serviceDescription}}</p>
            {{/if}}
        </div>
    </div>
    
    <div class="section">
        <div class="section-number">2</div>
        <h2 class="section-title">Contract Term</h2>
        <div class="section-content">
            <p>This Agreement shall commence on <strong>{{formatDate data.effectiveDate "DD MMM YYYY"}}</strong> and shall continue until <strong>{{formatDate data.expirationDate "DD MMM YYYY"}}</strong>, unless earlier terminated in accordance with the terms of this Agreement.</p>
            
            {{#if data.renewalTerms}}
            <div class="subsection">
                <div class="subsection-title">Renewal Terms:</div>
                <p>{{data.renewalTerms}}</p>
            </div>
            {{/if}}
        </div>
    </div>
    
    <div class="financial-section">
        <h3>Compensation & Payment Terms</h3>
        
        {{#if data.services}}
        <table class="financial-table">
            <thead>
                <tr>
                    <th>Service</th>
                    <th>Frequency</th>
                    <th style="text-align: right;">Amount</th>
                </tr>
            </thead>
            <tbody>
                {{#each data.services}}
                <tr>
                    <td>{{this.name}}</td>
                    <td>{{this.frequency}}</td>
                    <td style="text-align: right;">{{formatCurrency this.amount}}</td>
                </tr>
                {{/each}}
                <tr>
                    <td colspan="2"><strong>Total Contract Value</strong></td>
                    <td style="text-align: right;"><strong>{{formatCurrency data.totalAmount}}</strong></td>
                </tr>
            </tbody>
        </table>
        {{else}}
        <p style="font-size: 18px; font-weight: bold; color: #2e7d32; text-align: center;">
            Total Contract Value: {{formatCurrency data.totalAmount}}
        </p>
        {{/if}}
        
        <div class="subsection">
            <div class="subsection-title">Payment Schedule:</div>
            <ul class="terms-list">
                {{#if data.paymentSchedule}}
                {{#each data.paymentSchedule}}
                <li>{{this}}</li>
                {{/each}}
                {{else}}
                <li>Payment due {{data.paymentTerms}}</li>
                {{/if}}
            </ul>
        </div>
    </div>
    
    <div class="section">
        <div class="section-number">3</div>
        <h2 class="section-title">Responsibilities</h2>
        <div class="section-content">
            <div class="subsection">
                <div class="subsection-title">Service Provider Responsibilities:</div>
                <ul class="terms-list">
                    {{#if data.providerResponsibilities}}
                    {{#each data.providerResponsibilities}}
                    <li>{{this}}</li>
                    {{/each}}
                    {{else}}
                    <li>Perform all services in a professional and workmanlike manner</li>
                    <li>Maintain all necessary licenses and insurance</li>
                    <li>Provide services as specified in this Agreement</li>
                    {{/if}}
                </ul>
            </div>
            
            <div class="subsection">
                <div class="subsection-title">Client Responsibilities:</div>
                <ul class="terms-list">
                    {{#if data.clientResponsibilities}}
                    {{#each data.clientResponsibilities}}
                    <li>{{this}}</li>
                    {{/each}}
                    {{else}}
                    <li>Provide access to property/premises as needed</li>
                    <li>Make timely payments as specified in this Agreement</li>
                    <li>Provide accurate information necessary for service delivery</li>
                    {{/if}}
                </ul>
            </div>
        </div>
    </div>
    
    <div class="section">
        <div class="section-number">4</div>
        <h2 class="section-title">Termination</h2>
        <div class="section-content">
            <p>Either party may terminate this Agreement under the following conditions:</p>
            
            <ul class="terms-list">
                <li>By providing <strong>{{#if data.terminationNotice}}{{data.terminationNotice}}{{else}}30 days{{/if}}</strong> written notice to the other party</li>
                <li>Immediately upon material breach of this Agreement by the other party</li>
                <li>Immediately if the other party becomes insolvent or files for bankruptcy</li>
            </ul>
            
            {{#if data.terminationPenalty}}
            <div class="highlight-box">
                <h4>Early Termination Fee</h4>
                <p>{{data.terminationPenalty}}</p>
            </div>
            {{/if}}
        </div>
    </div>
    
    <div class="section">
        <div class="section-number">5</div>
        <h2 class="section-title">Warranties and Guarantees</h2>
        <div class="section-content">
            {{#if data.warranties}}
            <p>{{data.warranties}}</p>
            {{else}}
            <p>The Service Provider warrants that all services will be performed in a professional and workmanlike manner in accordance with industry standards. Any deficiencies in workmanship will be corrected at no additional charge within a reasonable time period.</p>
            {{/if}}
        </div>
    </div>
    
    <div class="section">
        <div class="section-number">6</div>
        <h2 class="section-title">Liability and Insurance</h2>
        <div class="section-content">
            <p>Service Provider maintains appropriate insurance coverage and agrees to indemnify and hold harmless the Client from any claims arising from the performance of services under this Agreement, except to the extent caused by Client's negligence or willful misconduct.</p>
            
            {{#if data.insuranceCoverage}}
            <div class="subsection">
                <div class="subsection-title">Insurance Coverage:</div>
                <ul class="terms-list">
                    {{#each data.insuranceCoverage}}
                    <li>{{this}}</li>
                    {{/each}}
                </ul>
            </div>
            {{/if}}
        </div>
    </div>
    
    {{#if data.additionalTerms}}
    <div class="section">
        <div class="section-number">7</div>
        <h2 class="section-title">Additional Terms and Conditions</h2>
        <div class="section-content">
            <ul class="terms-list">
                {{#each data.additionalTerms}}
                <li>{{this}}</li>
                {{/each}}
            </ul>
        </div>
    </div>
    {{/if}}
    
    <div class="important-clause">
        <h4>Governing Law</h4>
        <p>This Agreement shall be governed by and construed in accordance with the laws of {{#if data.governingLaw}}{{data.governingLaw}}{{else}}the State of {{branding.state}}{{/if}}, without regard to its conflict of law provisions.</p>
    </div>
    
    <div class="signatures-section">
        <h2 class="signatures-title">Agreement Signatures</h2>
        <p class="agreement-text">
            By signing below, both parties acknowledge that they have read, understood, and agree to be bound by all terms and conditions of this Service Contract.
        </p>
        
        <div class="signature-blocks">
            <div class="signature-block">
                <div class="signature-label">Service Provider</div>
                <div class="signature-line">
                    <strong>{{branding.companyName}}</strong>
                </div>
                <div class="signature-info">
                    {{branding.address}}<br>
                    {{branding.city}}, {{branding.state}} {{branding.zipCode}}
                </div>
                <div class="signature-date">
                    Date: _______________________
                </div>
            </div>
            
            <div class="signature-block">
                <div class="signature-label">Client</div>
                <div class="signature-line">
                    <strong>{{data.client.name}}</strong>
                </div>
                <div class="signature-info">
                    {{#if data.client.company}}{{data.client.company}}<br>{{/if}}
                    {{#if data.client.address}}{{data.client.address}}<br>{{/if}}
                    {{#if data.client.city}}{{data.client.city}}, {{data.client.state}} {{data.client.zipCode}}{{/if}}
                </div>
                <div class="signature-date">
                    Date: _______________________
                </div>
            </div>
        </div>
    </div>
    
    <div class="footer">
        <p>{{branding.companyName}} | {{branding.phone}} | {{branding.email}}</p>
        {{#if branding.website}}<p>{{branding.website}}</p>{{/if}}
        <p style="margin-top: 10px;">This is a legally binding contract. All parties should retain a copy for their records.</p>
        {{#if branding.footerText}}<p>{{branding.footerText}}</p>{{/if}}
    </div>
</body>
</html>$tpl_contract$,
    '',
    'Initial template version seeded from database migration',
    'published',
    CURRENT_TIMESTAMP, CURRENT_TIMESTAMP,
    '00000000-0000-0000-0000-000000000001'
) ON CONFLICT (template_id, version_number) DO NOTHING;

-- Template: Default Proposal & Invoice Template (proposal_invoice)
INSERT INTO documents_management.templates (
    id, tenant_id, name, document_type, description,
    html_template, css_content, version_number,
    is_default, is_active, is_system_template,
    created_at, updated_at, created_by
) VALUES (
    '01234567-89ab-cdef-0123-456789abcdef',
    '00000000-0000-0000-0000-000000000001',
    'Default Proposal & Invoice Template',
    'proposal_invoice',
    'System default proposal that converts to invoice',
    $tpl_proposal$<!DOCTYPE html>
<html lang="{{metadata.language}}">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Proposal & Invoice {{data.proposalNumber}}</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        
        body {
            font-family: 'Helvetica Neue', Arial, sans-serif;
            font-size: 12px;
            line-height: 1.6;
            color: #333;
            padding: 40px;
        }
        
        .header {
            display: flex;
            justify-content: space-between;
            align-items: flex-start;
            margin-bottom: 30px;
            padding-bottom: 20px;
            border-bottom: 2px solid {{branding.primaryColor}};
        }
        
        .company-info { flex: 1; }
        
        .company-logo img {
            max-height: 70px;
            margin-bottom: 10px;
        }
        
        .company-name {
            font-size: 22px;
            font-weight: bold;
            color: {{branding.primaryColor}};
            margin-bottom: 8px;
        }
        
        .company-details {
            color: #666;
            font-size: 11px;
            line-height: 1.8;
        }
        
        .proposal-title {
            text-align: right;
            flex: 1;
        }
        
        .proposal-title h1 {
            font-size: 36px;
            color: {{branding.primaryColor}};
            margin-bottom: 5px;
        }
        
        .proposal-subtitle {
            font-size: 14px;
            color: #666;
            font-weight: 600;
        }
        
        .status-badge {
            display: inline-block;
            padding: 6px 15px;
            border-radius: 20px;
            font-size: 11px;
            font-weight: bold;
            text-transform: uppercase;
            margin-top: 10px;
        }
        
        .status-draft {
            background: #fff3e0;
            color: #e65100;
        }
        
        .status-pending {
            background: #e3f2fd;
            color: #1565c0;
        }
        
        .status-accepted {
            background: #e8f5e9;
            color: #2e7d32;
        }
        
        .meta-grid {
            display: grid;
            grid-template-columns: repeat(3, 1fr);
            gap: 20px;
            margin-bottom: 30px;
        }
        
        .meta-box {
            background: #f8f9fa;
            padding: 15px;
            border-radius: 5px;
            border-left: 4px solid {{branding.primaryColor}};
        }
        
        .meta-label {
            font-size: 10px;
            text-transform: uppercase;
            color: #666;
            font-weight: 600;
            letter-spacing: 1px;
            margin-bottom: 5px;
        }
        
        .meta-value {
            font-size: 14px;
            color: #333;
            font-weight: 600;
        }
        
        .parties-section {
            display: grid;
            grid-template-columns: 1fr 1fr;
            gap: 20px;
            margin-bottom: 30px;
        }
        
        .party-box {
            background: #f8f9fa;
            padding: 20px;
            border-radius: 5px;
        }
        
        .party-box h3 {
            font-size: 14px;
            color: {{branding.primaryColor}};
            margin-bottom: 10px;
            text-transform: uppercase;
            letter-spacing: 1px;
        }
        
        .party-box address {
            font-style: normal;
            line-height: 1.8;
            color: #555;
        }
        
        .intro-section {
            background: linear-gradient(135deg, #e3f2fd 0%, #bbdefb 100%);
            padding: 25px;
            border-radius: 10px;
            margin-bottom: 30px;
            border-left: 5px solid #2196f3;
        }
        
        .intro-section h2 {
            font-size: 18px;
            color: #1565c0;
            margin-bottom: 15px;
            text-transform: uppercase;
        }
        
        .intro-section p {
            line-height: 1.8;
            color: #555;
        }
        
        .project-details {
            background: #fff;
            border: 2px solid #e0e0e0;
            padding: 25px;
            border-radius: 5px;
            margin-bottom: 30px;
        }
        
        .project-details h3 {
            font-size: 16px;
            color: {{branding.primaryColor}};
            margin-bottom: 15px;
            padding-bottom: 10px;
            border-bottom: 2px solid #e0e0e0;
        }
        
        .items-table {
            width: 100%;
            border-collapse: collapse;
            margin: 25px 0;
            background: white;
            box-shadow: 0 2px 5px rgba(0,0,0,0.05);
        }
        
        .items-table thead {
            background: {{branding.primaryColor}};
            color: white;
        }
        
        .items-table th {
            padding: 15px;
            text-align: left;
            font-weight: 600;
            text-transform: uppercase;
            font-size: 11px;
            letter-spacing: 0.5px;
        }
        
        .items-table th.text-right,
        .items-table td.text-right {
            text-align: right;
        }
        
        .items-table tbody tr {
            border-bottom: 1px solid #e0e0e0;
        }
        
        .items-table tbody tr:hover {
            background: #f8f9fa;
        }
        
        .items-table td {
            padding: 15px;
            color: #555;
        }
        
        .item-title {
            font-weight: 600;
            color: #333;
            margin-bottom: 3px;
        }
        
        .item-description {
            color: #888;
            font-size: 11px;
            line-height: 1.6;
        }
        
        .totals-section {
            display: flex;
            justify-content: flex-end;
            margin-bottom: 30px;
        }
        
        .totals {
            width: 400px;
            background: #f8f9fa;
            padding: 25px;
            border-radius: 5px;
            border: 2px solid #e0e0e0;
        }
        
        .totals-row {
            display: flex;
            justify-content: space-between;
            padding: 10px 0;
            border-bottom: 1px solid #e0e0e0;
            font-size: 13px;
        }
        
        .totals-row.total {
            font-size: 18px;
            font-weight: bold;
            color: {{branding.primaryColor}};
            border-top: 2px solid {{branding.primaryColor}};
            border-bottom: none;
            padding-top: 15px;
            margin-top: 10px;
        }
        
        .validity-section {
            background: #fff3e0;
            border-left: 4px solid #ff9800;
            padding: 20px;
            border-radius: 5px;
            margin-bottom: 25px;
        }
        
        .validity-section h4 {
            color: #e65100;
            margin-bottom: 10px;
            font-size: 13px;
            text-transform: uppercase;
        }
        
        .validity-section p {
            color: #555;
            line-height: 1.8;
        }
        
        .terms-section {
            background: #e8f5e9;
            padding: 25px;
            border-radius: 5px;
            margin-bottom: 25px;
            border-left: 4px solid #4caf50;
        }
        
        .terms-section h3 {
            font-size: 16px;
            color: #2e7d32;
            margin-bottom: 15px;
            text-transform: uppercase;
        }
        
        .terms-list {
            list-style: none;
            padding-left: 0;
        }
        
        .terms-list li {
            padding: 8px 0 8px 25px;
            position: relative;
            color: #555;
        }
        
        .terms-list li:before {
            content: "✓";
            position: absolute;
            left: 0;
            color: #4caf50;
            font-weight: bold;
            font-size: 14px;
        }
        
        .acceptance-section {
            background: linear-gradient(135deg, #e8f5e9 0%, #c8e6c9 100%);
            padding: 30px;
            border-radius: 10px;
            margin: 30px 0;
            border: 3px solid #4caf50;
        }
        
        .acceptance-section h3 {
            font-size: 20px;
            color: #2e7d32;
            margin-bottom: 20px;
            text-align: center;
            text-transform: uppercase;
        }
        
        .acceptance-text {
            text-align: center;
            margin-bottom: 30px;
            font-size: 13px;
            color: #555;
        }
        
        .signature-blocks {
            display: grid;
            grid-template-columns: 1fr 1fr;
            gap: 30px;
            margin-top: 30px;
        }
        
        .signature-box {
            background: white;
            padding: 25px;
            border-radius: 5px;
            border: 2px solid #e0e0e0;
        }
        
        .signature-label {
            font-size: 11px;
            text-transform: uppercase;
            color: #666;
            font-weight: 600;
            margin-bottom: 10px;
        }
        
        .signature-line {
            border-top: 2px solid #333;
            margin: 50px 0 10px 0;
            padding-top: 10px;
        }
        
        .footer {
            text-align: center;
            padding-top: 25px;
            margin-top: 30px;
            border-top: 2px solid #e0e0e0;
            color: #888;
            font-size: 10px;
        }
        
        @media print {
            body { padding: 20px; }
            .items-table tbody tr:hover { background: none; }
        }
    </style>
</head>
<body>
    <div class="header">
        <div class="company-info">
            {{#if branding.logoUrl}}
            <div class="company-logo">
                <img src="{{branding.logoUrl}}" alt="{{branding.companyName}}">
            </div>
            {{/if}}
            <div class="company-name">{{branding.companyName}}</div>
            <div class="company-details">
                {{#if branding.address}}{{branding.address}}<br>{{/if}}
                {{#if branding.city}}{{branding.city}}, {{/if}}{{#if branding.state}}{{branding.state}} {{/if}}{{#if branding.zipCode}}{{branding.zipCode}}{{/if}}<br>
                {{#if branding.phone}}Phone: {{branding.phone}}<br>{{/if}}
                {{#if branding.email}}Email: {{branding.email}}{{/if}}
            </div>
        </div>
        
        <div class="proposal-title">
            <h1>PROPOSAL</h1>
            <div class="proposal-subtitle">& Invoice Preview</div>
            <span class="status-badge status-{{lowerCase data.status}}">{{data.status}}</span>
        </div>
    </div>
    
    <div class="meta-grid">
        <div class="meta-box">
            <div class="meta-label">Proposal Number</div>
            <div class="meta-value">{{data.proposalNumber}}</div>
        </div>
        <div class="meta-box">
            <div class="meta-label">Date</div>
            <div class="meta-value">{{formatDate data.proposalDate "DD MMM YYYY"}}</div>
        </div>
        <div class="meta-box">
            <div class="meta-label">Valid Until</div>
            <div class="meta-value">{{formatDate data.validUntil "DD MMM YYYY"}}</div>
        </div>
    </div>
    
    <div class="parties-section">
        <div class="party-box">
            <h3>Prepared For</h3>
            <address>
                <strong>{{data.client.name}}</strong><br>
                {{#if data.client.company}}{{data.client.company}}<br>{{/if}}
                {{#if data.client.address}}{{data.client.address}}<br>{{/if}}
                {{#if data.client.city}}{{data.client.city}}, {{/if}}{{#if data.client.state}}{{data.client.state}} {{/if}}{{#if data.client.zipCode}}{{data.client.zipCode}}{{/if}}<br>
                {{#if data.client.email}}{{data.client.email}}<br>{{/if}}
                {{#if data.client.phone}}{{data.client.phone}}{{/if}}
            </address>
        </div>
        
        {{#if data.project}}
        <div class="party-box" style="background: #e8f5e9;">
            <h3 style="color: #2e7d32;">Project Location</h3>
            <address>
                <strong>{{data.project.address}}</strong><br>
                {{#if data.project.unit}}Unit: {{data.project.unit}}<br>{{/if}}
                {{data.project.city}}, {{data.project.state}} {{data.project.zipCode}}
            </address>
        </div>
        {{/if}}
    </div>
    
    {{#if data.introduction}}
    <div class="intro-section">
        <h2>About This Proposal</h2>
        <p>{{data.introduction}}</p>
    </div>
    {{/if}}
    
    {{#if data.projectDetails}}
    <div class="project-details">
        <h3>Project Details</h3>
        <p>{{data.projectDetails}}</p>
    </div>
    {{/if}}
    
    <h2 style="font-size: 22px; color: {{branding.primaryColor}}; margin: 30px 0 20px 0; padding-bottom: 15px; border-bottom: 2px solid {{branding.primaryColor}}; text-transform: uppercase;">Proposed Services & Pricing</h2>
    
    <table class="items-table">
        <thead>
            <tr>
                <th style="width: 50%;">Service/Item</th>
                <th class="text-center" style="width: 10%;">Qty</th>
                <th class="text-right" style="width: 15%;">Unit Price</th>
                <th class="text-right" style="width: 10%;">Tax</th>
                <th class="text-right" style="width: 15%;">Amount</th>
            </tr>
        </thead>
        <tbody>
            {{#each data.items}}
            <tr>
                <td>
                    <div class="item-title">{{this.name}}</div>
                    {{#if this.description}}
                    <div class="item-description">{{this.description}}</div>
                    {{/if}}
                </td>
                <td class="text-center">{{this.quantity}}</td>
                <td class="text-right">{{formatCurrency this.unitPrice}}</td>
                <td class="text-right">{{#if this.taxAmount}}{{formatCurrency this.taxAmount}}{{else}}-{{/if}}</td>
                <td class="text-right"><strong>{{formatCurrency this.totalAmount}}</strong></td>
            </tr>
            {{/each}}
        </tbody>
    </table>
    
    <div class="totals-section">
        <div class="totals">
            <div class="totals-row">
                <span>Subtotal:</span>
                <span>{{formatCurrency data.subtotal}}</span>
            </div>
            {{#if data.discount}}
            <div class="totals-row">
                <span>Discount {{#if data.discountPercent}}({{data.discountPercent}}%){{/if}}:</span>
                <span>-{{formatCurrency data.discount}}</span>
            </div>
            {{/if}}
            {{#if data.taxAmount}}
            <div class="totals-row">
                <span>Tax:</span>
                <span>{{formatCurrency data.taxAmount}}</span>
            </div>
            {{/if}}
            <div class="totals-row total">
                <span>TOTAL:</span>
                <span>{{formatCurrency data.total}}</span>
            </div>
        </div>
    </div>
    
    <div class="validity-section">
        <h4>⏰ Proposal Validity</h4>
    <p>This proposal is valid until <strong>{{formatDate data.validUntil "DD MMM YYYY"}}</strong>. Pricing and availability are subject to change after this date. We recommend accepting this proposal promptly to secure current rates.</p>
    </div>
    
    {{#if data.terms}}
    <div class="terms-section">
        <h3>Terms & Conditions</h3>
        <ul class="terms-list">
            {{#each data.terms}}
            <li>{{this}}</li>
            {{/each}}
        </ul>
    </div>
    {{/if}}
    
    {{#if data.paymentTerms}}
    <div style="background: #e3f2fd; padding: 25px; border-radius: 5px; margin-bottom: 25px; border-left: 4px solid #2196f3;">
        <h3 style="font-size: 16px; color: #1565c0; margin-bottom: 15px; text-transform: uppercase;">Payment Terms</h3>
        <ul class="terms-list">
            {{#each data.paymentTerms}}
            <li style="color: #555;">{{this}}</li>
            {{/each}}
        </ul>
    </div>
    {{/if}}
    
    {{#if data.notes}}
    <div style="background: #fffbea; border-left: 4px solid #ffa500; padding: 20px; border-radius: 5px; margin-bottom: 25px;">
        <h4 style="color: #e65100; margin-bottom: 10px; font-size: 13px; text-transform: uppercase;">Additional Notes</h4>
        <p style="color: #555; line-height: 1.8;">{{data.notes}}</p>
    </div>
    {{/if}}
    
    <div class="acceptance-section">
        <h3>Proposal Acceptance</h3>
        <p class="acceptance-text">
            By signing below, the client accepts this proposal and authorizes {{branding.companyName}} to proceed with the services outlined above. Upon acceptance, this proposal becomes a binding agreement and an invoice will be generated.
        </p>
        
        <div class="signature-blocks">
            <div class="signature-box">
                <div class="signature-label">Prepared By</div>
                <div class="signature-line">
                    <strong>{{branding.companyName}}</strong>
                </div>
                <div style="margin-top: 10px; font-size: 11px; color: #666;">
                    {{#if data.preparedBy}}{{data.preparedBy}}<br>{{/if}}
                    Date: {{formatDate data.proposalDate "DD MMM YYYY"}}
                </div>
            </div>
            
            <div class="signature-box">
                <div class="signature-label">Accepted By (Client)</div>
                <div class="signature-line">
                    {{data.client.name}}
                </div>
                <div style="margin-top: 10px; font-size: 11px; color: #666;">
                    Date: _______________________
                </div>
            </div>
        </div>
    </div>
    
    <div class="footer">
        {{#if branding.footerText}}
        <p>{{branding.footerText}}</p>
        {{/if}}
        <p><strong>{{branding.companyName}}</strong> | {{branding.phone}} | {{branding.email}}</p>
        {{#if branding.website}}<p>{{branding.website}}</p>{{/if}}
        <p style="margin-top: 10px;">Thank you for considering our services. We look forward to working with you!</p>
    </div>
</body>
</html>$tpl_proposal$,
    '',
    1,
    false, true, true,
    CURRENT_TIMESTAMP, CURRENT_TIMESTAMP,
    '00000000-0000-0000-0000-000000000001'
) ON CONFLICT (id) DO NOTHING;

-- Version for proposal_invoice template
INSERT INTO documents_management.template_versions (
    id, template_id, version_number,
    html_template, css_content, changelog,
    status, published_at, created_at, created_by
) VALUES (
    gen_random_uuid(),
    '01234567-89ab-cdef-0123-456789abcdef',
    1,
    $tpl_proposal$<!DOCTYPE html>
<html lang="{{metadata.language}}">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Proposal & Invoice {{data.proposalNumber}}</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        
        body {
            font-family: 'Helvetica Neue', Arial, sans-serif;
            font-size: 12px;
            line-height: 1.6;
            color: #333;
            padding: 40px;
        }
        
        .header {
            display: flex;
            justify-content: space-between;
            align-items: flex-start;
            margin-bottom: 30px;
            padding-bottom: 20px;
            border-bottom: 2px solid {{branding.primaryColor}};
        }
        
        .company-info { flex: 1; }
        
        .company-logo img {
            max-height: 70px;
            margin-bottom: 10px;
        }
        
        .company-name {
            font-size: 22px;
            font-weight: bold;
            color: {{branding.primaryColor}};
            margin-bottom: 8px;
        }
        
        .company-details {
            color: #666;
            font-size: 11px;
            line-height: 1.8;
        }
        
        .proposal-title {
            text-align: right;
            flex: 1;
        }
        
        .proposal-title h1 {
            font-size: 36px;
            color: {{branding.primaryColor}};
            margin-bottom: 5px;
        }
        
        .proposal-subtitle {
            font-size: 14px;
            color: #666;
            font-weight: 600;
        }
        
        .status-badge {
            display: inline-block;
            padding: 6px 15px;
            border-radius: 20px;
            font-size: 11px;
            font-weight: bold;
            text-transform: uppercase;
            margin-top: 10px;
        }
        
        .status-draft {
            background: #fff3e0;
            color: #e65100;
        }
        
        .status-pending {
            background: #e3f2fd;
            color: #1565c0;
        }
        
        .status-accepted {
            background: #e8f5e9;
            color: #2e7d32;
        }
        
        .meta-grid {
            display: grid;
            grid-template-columns: repeat(3, 1fr);
            gap: 20px;
            margin-bottom: 30px;
        }
        
        .meta-box {
            background: #f8f9fa;
            padding: 15px;
            border-radius: 5px;
            border-left: 4px solid {{branding.primaryColor}};
        }
        
        .meta-label {
            font-size: 10px;
            text-transform: uppercase;
            color: #666;
            font-weight: 600;
            letter-spacing: 1px;
            margin-bottom: 5px;
        }
        
        .meta-value {
            font-size: 14px;
            color: #333;
            font-weight: 600;
        }
        
        .parties-section {
            display: grid;
            grid-template-columns: 1fr 1fr;
            gap: 20px;
            margin-bottom: 30px;
        }
        
        .party-box {
            background: #f8f9fa;
            padding: 20px;
            border-radius: 5px;
        }
        
        .party-box h3 {
            font-size: 14px;
            color: {{branding.primaryColor}};
            margin-bottom: 10px;
            text-transform: uppercase;
            letter-spacing: 1px;
        }
        
        .party-box address {
            font-style: normal;
            line-height: 1.8;
            color: #555;
        }
        
        .intro-section {
            background: linear-gradient(135deg, #e3f2fd 0%, #bbdefb 100%);
            padding: 25px;
            border-radius: 10px;
            margin-bottom: 30px;
            border-left: 5px solid #2196f3;
        }
        
        .intro-section h2 {
            font-size: 18px;
            color: #1565c0;
            margin-bottom: 15px;
            text-transform: uppercase;
        }
        
        .intro-section p {
            line-height: 1.8;
            color: #555;
        }
        
        .project-details {
            background: #fff;
            border: 2px solid #e0e0e0;
            padding: 25px;
            border-radius: 5px;
            margin-bottom: 30px;
        }
        
        .project-details h3 {
            font-size: 16px;
            color: {{branding.primaryColor}};
            margin-bottom: 15px;
            padding-bottom: 10px;
            border-bottom: 2px solid #e0e0e0;
        }
        
        .items-table {
            width: 100%;
            border-collapse: collapse;
            margin: 25px 0;
            background: white;
            box-shadow: 0 2px 5px rgba(0,0,0,0.05);
        }
        
        .items-table thead {
            background: {{branding.primaryColor}};
            color: white;
        }
        
        .items-table th {
            padding: 15px;
            text-align: left;
            font-weight: 600;
            text-transform: uppercase;
            font-size: 11px;
            letter-spacing: 0.5px;
        }
        
        .items-table th.text-right,
        .items-table td.text-right {
            text-align: right;
        }
        
        .items-table tbody tr {
            border-bottom: 1px solid #e0e0e0;
        }
        
        .items-table tbody tr:hover {
            background: #f8f9fa;
        }
        
        .items-table td {
            padding: 15px;
            color: #555;
        }
        
        .item-title {
            font-weight: 600;
            color: #333;
            margin-bottom: 3px;
        }
        
        .item-description {
            color: #888;
            font-size: 11px;
            line-height: 1.6;
        }
        
        .totals-section {
            display: flex;
            justify-content: flex-end;
            margin-bottom: 30px;
        }
        
        .totals {
            width: 400px;
            background: #f8f9fa;
            padding: 25px;
            border-radius: 5px;
            border: 2px solid #e0e0e0;
        }
        
        .totals-row {
            display: flex;
            justify-content: space-between;
            padding: 10px 0;
            border-bottom: 1px solid #e0e0e0;
            font-size: 13px;
        }
        
        .totals-row.total {
            font-size: 18px;
            font-weight: bold;
            color: {{branding.primaryColor}};
            border-top: 2px solid {{branding.primaryColor}};
            border-bottom: none;
            padding-top: 15px;
            margin-top: 10px;
        }
        
        .validity-section {
            background: #fff3e0;
            border-left: 4px solid #ff9800;
            padding: 20px;
            border-radius: 5px;
            margin-bottom: 25px;
        }
        
        .validity-section h4 {
            color: #e65100;
            margin-bottom: 10px;
            font-size: 13px;
            text-transform: uppercase;
        }
        
        .validity-section p {
            color: #555;
            line-height: 1.8;
        }
        
        .terms-section {
            background: #e8f5e9;
            padding: 25px;
            border-radius: 5px;
            margin-bottom: 25px;
            border-left: 4px solid #4caf50;
        }
        
        .terms-section h3 {
            font-size: 16px;
            color: #2e7d32;
            margin-bottom: 15px;
            text-transform: uppercase;
        }
        
        .terms-list {
            list-style: none;
            padding-left: 0;
        }
        
        .terms-list li {
            padding: 8px 0 8px 25px;
            position: relative;
            color: #555;
        }
        
        .terms-list li:before {
            content: "✓";
            position: absolute;
            left: 0;
            color: #4caf50;
            font-weight: bold;
            font-size: 14px;
        }
        
        .acceptance-section {
            background: linear-gradient(135deg, #e8f5e9 0%, #c8e6c9 100%);
            padding: 30px;
            border-radius: 10px;
            margin: 30px 0;
            border: 3px solid #4caf50;
        }
        
        .acceptance-section h3 {
            font-size: 20px;
            color: #2e7d32;
            margin-bottom: 20px;
            text-align: center;
            text-transform: uppercase;
        }
        
        .acceptance-text {
            text-align: center;
            margin-bottom: 30px;
            font-size: 13px;
            color: #555;
        }
        
        .signature-blocks {
            display: grid;
            grid-template-columns: 1fr 1fr;
            gap: 30px;
            margin-top: 30px;
        }
        
        .signature-box {
            background: white;
            padding: 25px;
            border-radius: 5px;
            border: 2px solid #e0e0e0;
        }
        
        .signature-label {
            font-size: 11px;
            text-transform: uppercase;
            color: #666;
            font-weight: 600;
            margin-bottom: 10px;
        }
        
        .signature-line {
            border-top: 2px solid #333;
            margin: 50px 0 10px 0;
            padding-top: 10px;
        }
        
        .footer {
            text-align: center;
            padding-top: 25px;
            margin-top: 30px;
            border-top: 2px solid #e0e0e0;
            color: #888;
            font-size: 10px;
        }
        
        @media print {
            body { padding: 20px; }
            .items-table tbody tr:hover { background: none; }
        }
    </style>
</head>
<body>
    <div class="header">
        <div class="company-info">
            {{#if branding.logoUrl}}
            <div class="company-logo">
                <img src="{{branding.logoUrl}}" alt="{{branding.companyName}}">
            </div>
            {{/if}}
            <div class="company-name">{{branding.companyName}}</div>
            <div class="company-details">
                {{#if branding.address}}{{branding.address}}<br>{{/if}}
                {{#if branding.city}}{{branding.city}}, {{/if}}{{#if branding.state}}{{branding.state}} {{/if}}{{#if branding.zipCode}}{{branding.zipCode}}{{/if}}<br>
                {{#if branding.phone}}Phone: {{branding.phone}}<br>{{/if}}
                {{#if branding.email}}Email: {{branding.email}}{{/if}}
            </div>
        </div>
        
        <div class="proposal-title">
            <h1>PROPOSAL</h1>
            <div class="proposal-subtitle">& Invoice Preview</div>
            <span class="status-badge status-{{lowerCase data.status}}">{{data.status}}</span>
        </div>
    </div>
    
    <div class="meta-grid">
        <div class="meta-box">
            <div class="meta-label">Proposal Number</div>
            <div class="meta-value">{{data.proposalNumber}}</div>
        </div>
        <div class="meta-box">
            <div class="meta-label">Date</div>
            <div class="meta-value">{{formatDate data.proposalDate "DD MMM YYYY"}}</div>
        </div>
        <div class="meta-box">
            <div class="meta-label">Valid Until</div>
            <div class="meta-value">{{formatDate data.validUntil "DD MMM YYYY"}}</div>
        </div>
    </div>
    
    <div class="parties-section">
        <div class="party-box">
            <h3>Prepared For</h3>
            <address>
                <strong>{{data.client.name}}</strong><br>
                {{#if data.client.company}}{{data.client.company}}<br>{{/if}}
                {{#if data.client.address}}{{data.client.address}}<br>{{/if}}
                {{#if data.client.city}}{{data.client.city}}, {{/if}}{{#if data.client.state}}{{data.client.state}} {{/if}}{{#if data.client.zipCode}}{{data.client.zipCode}}{{/if}}<br>
                {{#if data.client.email}}{{data.client.email}}<br>{{/if}}
                {{#if data.client.phone}}{{data.client.phone}}{{/if}}
            </address>
        </div>
        
        {{#if data.project}}
        <div class="party-box" style="background: #e8f5e9;">
            <h3 style="color: #2e7d32;">Project Location</h3>
            <address>
                <strong>{{data.project.address}}</strong><br>
                {{#if data.project.unit}}Unit: {{data.project.unit}}<br>{{/if}}
                {{data.project.city}}, {{data.project.state}} {{data.project.zipCode}}
            </address>
        </div>
        {{/if}}
    </div>
    
    {{#if data.introduction}}
    <div class="intro-section">
        <h2>About This Proposal</h2>
        <p>{{data.introduction}}</p>
    </div>
    {{/if}}
    
    {{#if data.projectDetails}}
    <div class="project-details">
        <h3>Project Details</h3>
        <p>{{data.projectDetails}}</p>
    </div>
    {{/if}}
    
    <h2 style="font-size: 22px; color: {{branding.primaryColor}}; margin: 30px 0 20px 0; padding-bottom: 15px; border-bottom: 2px solid {{branding.primaryColor}}; text-transform: uppercase;">Proposed Services & Pricing</h2>
    
    <table class="items-table">
        <thead>
            <tr>
                <th style="width: 50%;">Service/Item</th>
                <th class="text-center" style="width: 10%;">Qty</th>
                <th class="text-right" style="width: 15%;">Unit Price</th>
                <th class="text-right" style="width: 10%;">Tax</th>
                <th class="text-right" style="width: 15%;">Amount</th>
            </tr>
        </thead>
        <tbody>
            {{#each data.items}}
            <tr>
                <td>
                    <div class="item-title">{{this.name}}</div>
                    {{#if this.description}}
                    <div class="item-description">{{this.description}}</div>
                    {{/if}}
                </td>
                <td class="text-center">{{this.quantity}}</td>
                <td class="text-right">{{formatCurrency this.unitPrice}}</td>
                <td class="text-right">{{#if this.taxAmount}}{{formatCurrency this.taxAmount}}{{else}}-{{/if}}</td>
                <td class="text-right"><strong>{{formatCurrency this.totalAmount}}</strong></td>
            </tr>
            {{/each}}
        </tbody>
    </table>
    
    <div class="totals-section">
        <div class="totals">
            <div class="totals-row">
                <span>Subtotal:</span>
                <span>{{formatCurrency data.subtotal}}</span>
            </div>
            {{#if data.discount}}
            <div class="totals-row">
                <span>Discount {{#if data.discountPercent}}({{data.discountPercent}}%){{/if}}:</span>
                <span>-{{formatCurrency data.discount}}</span>
            </div>
            {{/if}}
            {{#if data.taxAmount}}
            <div class="totals-row">
                <span>Tax:</span>
                <span>{{formatCurrency data.taxAmount}}</span>
            </div>
            {{/if}}
            <div class="totals-row total">
                <span>TOTAL:</span>
                <span>{{formatCurrency data.total}}</span>
            </div>
        </div>
    </div>
    
    <div class="validity-section">
        <h4>⏰ Proposal Validity</h4>
    <p>This proposal is valid until <strong>{{formatDate data.validUntil "DD MMM YYYY"}}</strong>. Pricing and availability are subject to change after this date. We recommend accepting this proposal promptly to secure current rates.</p>
    </div>
    
    {{#if data.terms}}
    <div class="terms-section">
        <h3>Terms & Conditions</h3>
        <ul class="terms-list">
            {{#each data.terms}}
            <li>{{this}}</li>
            {{/each}}
        </ul>
    </div>
    {{/if}}
    
    {{#if data.paymentTerms}}
    <div style="background: #e3f2fd; padding: 25px; border-radius: 5px; margin-bottom: 25px; border-left: 4px solid #2196f3;">
        <h3 style="font-size: 16px; color: #1565c0; margin-bottom: 15px; text-transform: uppercase;">Payment Terms</h3>
        <ul class="terms-list">
            {{#each data.paymentTerms}}
            <li style="color: #555;">{{this}}</li>
            {{/each}}
        </ul>
    </div>
    {{/if}}
    
    {{#if data.notes}}
    <div style="background: #fffbea; border-left: 4px solid #ffa500; padding: 20px; border-radius: 5px; margin-bottom: 25px;">
        <h4 style="color: #e65100; margin-bottom: 10px; font-size: 13px; text-transform: uppercase;">Additional Notes</h4>
        <p style="color: #555; line-height: 1.8;">{{data.notes}}</p>
    </div>
    {{/if}}
    
    <div class="acceptance-section">
        <h3>Proposal Acceptance</h3>
        <p class="acceptance-text">
            By signing below, the client accepts this proposal and authorizes {{branding.companyName}} to proceed with the services outlined above. Upon acceptance, this proposal becomes a binding agreement and an invoice will be generated.
        </p>
        
        <div class="signature-blocks">
            <div class="signature-box">
                <div class="signature-label">Prepared By</div>
                <div class="signature-line">
                    <strong>{{branding.companyName}}</strong>
                </div>
                <div style="margin-top: 10px; font-size: 11px; color: #666;">
                    {{#if data.preparedBy}}{{data.preparedBy}}<br>{{/if}}
                    Date: {{formatDate data.proposalDate "DD MMM YYYY"}}
                </div>
            </div>
            
            <div class="signature-box">
                <div class="signature-label">Accepted By (Client)</div>
                <div class="signature-line">
                    {{data.client.name}}
                </div>
                <div style="margin-top: 10px; font-size: 11px; color: #666;">
                    Date: _______________________
                </div>
            </div>
        </div>
    </div>
    
    <div class="footer">
        {{#if branding.footerText}}
        <p>{{branding.footerText}}</p>
        {{/if}}
        <p><strong>{{branding.companyName}}</strong> | {{branding.phone}} | {{branding.email}}</p>
        {{#if branding.website}}<p>{{branding.website}}</p>{{/if}}
        <p style="margin-top: 10px;">Thank you for considering our services. We look forward to working with you!</p>
    </div>
</body>
</html>$tpl_proposal$,
    '',
    'Initial template version seeded from database migration',
    'published',
    CURRENT_TIMESTAMP, CURRENT_TIMESTAMP,
    '00000000-0000-0000-0000-000000000001'
) ON CONFLICT (template_id, version_number) DO NOTHING;

-- Set is_default = true only where no other default already exists for that (tenant_id, document_type).
-- This avoids violating idx_unique_default_template_per_tenant_document_type when earlier
-- migrations (e.g. termination notice, tax statement) already seeded a default for the same type.
UPDATE documents_management.templates t
SET is_default = true
WHERE t.id IN (
    'ce2eef7a-0196-4608-a242-769b43eaf5bf',
    'b2c3d4e5-f6a7-4b5c-9d0e-1f2a3b4c5d6e',
    'a1b2c3d4-e5f6-4a5b-8c9d-0e1f2a3b4c5d',
    '7a0a5a31-7c0b-4a6c-86a0-3b3f9a5c2d1e',
    '0f1e2d3c-4b5a-6978-8091-a2b3c4d5e6f7',
    '12345678-90ab-cdef-1234-567890abcdef',
    'abcdef12-3456-7890-abcd-ef1234567890',
    'fedcba98-7654-3210-fedc-ba9876543210',
    '9c8b7a6d-5e4f-3a2b-1c0d-efab12345678',
    '89abcdef-0123-4567-89ab-cdef01234567',
    '01234567-89ab-cdef-0123-456789abcdef'
  )
  AND NOT EXISTS (
    SELECT 1 FROM documents_management.templates other
    WHERE other.tenant_id = t.tenant_id
      AND other.document_type = t.document_type
      AND other.is_default = true
      AND other.id != t.id
  );

-- Link current_version_id for all seeded templates
UPDATE documents_management.templates t
SET current_version_id = tv.id
FROM documents_management.template_versions tv
WHERE tv.template_id = t.id
  AND tv.version_number = 1
  AND t.current_version_id IS NULL
  AND t.id IN (
    'ce2eef7a-0196-4608-a242-769b43eaf5bf',
    'b2c3d4e5-f6a7-4b5c-9d0e-1f2a3b4c5d6e',
    'a1b2c3d4-e5f6-4a5b-8c9d-0e1f2a3b4c5d',
    '7a0a5a31-7c0b-4a6c-86a0-3b3f9a5c2d1e',
    '0f1e2d3c-4b5a-6978-8091-a2b3c4d5e6f7',
    '12345678-90ab-cdef-1234-567890abcdef',
    'abcdef12-3456-7890-abcd-ef1234567890',
    'fedcba98-7654-3210-fedc-ba9876543210',
    '9c8b7a6d-5e4f-3a2b-1c0d-efab12345678',
    '89abcdef-0123-4567-89ab-cdef01234567',
    '01234567-89ab-cdef-0123-456789abcdef'
  );
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM documents_management.template_versions
WHERE template_id IN (
    'ce2eef7a-0196-4608-a242-769b43eaf5bf',
    'b2c3d4e5-f6a7-4b5c-9d0e-1f2a3b4c5d6e',
    'a1b2c3d4-e5f6-4a5b-8c9d-0e1f2a3b4c5d',
    '7a0a5a31-7c0b-4a6c-86a0-3b3f9a5c2d1e',
    '0f1e2d3c-4b5a-6978-8091-a2b3c4d5e6f7',
    '12345678-90ab-cdef-1234-567890abcdef',
    'abcdef12-3456-7890-abcd-ef1234567890',
    'fedcba98-7654-3210-fedc-ba9876543210',
    '9c8b7a6d-5e4f-3a2b-1c0d-efab12345678',
    '89abcdef-0123-4567-89ab-cdef01234567',
    '01234567-89ab-cdef-0123-456789abcdef'
);

DELETE FROM documents_management.templates
WHERE id IN (
    'ce2eef7a-0196-4608-a242-769b43eaf5bf',
    'b2c3d4e5-f6a7-4b5c-9d0e-1f2a3b4c5d6e',
    'a1b2c3d4-e5f6-4a5b-8c9d-0e1f2a3b4c5d',
    '7a0a5a31-7c0b-4a6c-86a0-3b3f9a5c2d1e',
    '0f1e2d3c-4b5a-6978-8091-a2b3c4d5e6f7',
    '12345678-90ab-cdef-1234-567890abcdef',
    'abcdef12-3456-7890-abcd-ef1234567890',
    'fedcba98-7654-3210-fedc-ba9876543210',
    '9c8b7a6d-5e4f-3a2b-1c0d-efab12345678',
    '89abcdef-0123-4567-89ab-cdef01234567',
    '01234567-89ab-cdef-0123-456789abcdef'
);
-- +goose StatementEnd
