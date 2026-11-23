-- +goose Up
-- +goose StatementBegin
-- Migration: Fix the move_condition_report (état des lieux) default template's
--            language toggles.
-- Purpose:   The seeded template used Handlebars subexpressions
--            {{#if (eq language "fr")}} which the render engine does not evaluate
--            (it always takes the first branch — latent because francophone tenants
--            only ever render the FR branch). Replace with the boolean {{#if isFR}}
--            flag the assembler now provides, and collapse the keys line's nested
--            (eq ...) to a pre-localized {{this.keyLine}}. Applied by string replace
--            on the stored html so the large template body isn't re-embedded.
-- Date: 2026-10-24

UPDATE documents_management.templates
SET html_template = replace(
        replace(html_template, '(eq language "fr")', 'isFR'),
        '{{#each keys}}<li>{{this.label}} × {{this.count}} — {{#if (eq this.action "returned")}}{{#if (eq ../language "fr")}}rendue{{else}}returned{{/if}}{{else}}{{#if (eq ../language "fr")}}remise{{else}}handed over{{/if}}{{/if}}</li>{{/each}}',
        '{{#each keys}}<li>{{this.keyLine}}</li>{{/each}}'
    ),
    updated_at = CURRENT_TIMESTAMP
WHERE document_type = 'move_condition_report';

UPDATE documents_management.template_versions
SET html_template = replace(
        replace(html_template, '(eq language "fr")', 'isFR'),
        '{{#each keys}}<li>{{this.label}} × {{this.count}} — {{#if (eq this.action "returned")}}{{#if (eq ../language "fr")}}rendue{{else}}returned{{/if}}{{else}}{{#if (eq ../language "fr")}}remise{{else}}handed over{{/if}}{{/if}}</li>{{/each}}',
        '{{#each keys}}<li>{{this.keyLine}}</li>{{/each}}'
    )
WHERE template_id IN (SELECT id FROM documents_management.templates WHERE document_type = 'move_condition_report');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Revert isFR → the (eq language "fr") subexpression (keys line left as keyLine).
UPDATE documents_management.templates
SET html_template = replace(html_template, 'isFR', '(eq language "fr")')
WHERE document_type = 'move_condition_report';
UPDATE documents_management.template_versions
SET html_template = replace(html_template, 'isFR', '(eq language "fr")')
WHERE template_id IN (SELECT id FROM documents_management.templates WHERE document_type = 'move_condition_report');
-- +goose StatementEnd
