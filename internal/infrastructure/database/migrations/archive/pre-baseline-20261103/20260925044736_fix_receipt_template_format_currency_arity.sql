-- +goose Up
-- Migration: Fix formatCurrency arity in the seeded default receipt template
-- Purpose: The default receipt template (seeded by
--          20260319000004_seed_default_document_templates.sql, template_id
--          7a0a5a31-7c0b-4a6c-86a0-3b3f9a5c2d1e) calls the `formatCurrency`
--          Handlebars helper with a single argument in three places
--          ({{formatCurrency data.amountPaid}} / {{formatCurrency this.amount}}).
--          The helper is registered as formatCurrency(amount, currency, options)
--          (see handlebars_engine.go) — calling it with one argument passes the
--          raymond.Options value where `currency` is expected, panicking the
--          renderer and 500ing every receipt PDF. The invoice/owner-statement
--          templates already pass `data.currency` as the second argument (it
--          resolves from within an {{#each}} block too, since raymond walks up
--          the context stack for an unresolved path) — apply the same fix here.
-- Date: 2026-09-25

UPDATE documents_management.template_versions
SET html_template = replace(
                     replace(
                     replace(html_template,
        '<div class="amount">{{formatCurrency data.amountPaid}}</div>',
        '<div class="amount">{{formatCurrency data.amountPaid data.currency}}</div>'),
        '<div class="item-amount">{{formatCurrency this.amount}}</div>',
        '<div class="item-amount">{{formatCurrency this.amount data.currency}}</div>'),
        '<td><strong>{{formatCurrency data.amountPaid}}</strong></td>',
        '<td><strong>{{formatCurrency data.amountPaid data.currency}}</strong></td>')
WHERE template_id = '7a0a5a31-7c0b-4a6c-86a0-3b3f9a5c2d1e'
  AND html_template LIKE '%{{formatCurrency data.amountPaid}}%';

-- +goose Down
UPDATE documents_management.template_versions
SET html_template = replace(
                     replace(
                     replace(html_template,
        '<div class="amount">{{formatCurrency data.amountPaid data.currency}}</div>',
        '<div class="amount">{{formatCurrency data.amountPaid}}</div>'),
        '<div class="item-amount">{{formatCurrency this.amount data.currency}}</div>',
        '<div class="item-amount">{{formatCurrency this.amount}}</div>'),
        '<td><strong>{{formatCurrency data.amountPaid data.currency}}</strong></td>',
        '<td><strong>{{formatCurrency data.amountPaid}}</strong></td>')
WHERE template_id = '7a0a5a31-7c0b-4a6c-86a0-3b3f9a5c2d1e'
  AND html_template LIKE '%{{formatCurrency data.amountPaid data.currency}}%';
