/**
 * Replace Handlebars merge expressions in template HTML with styled placeholders
 * so previews show merge fields as-is (no fake data) with subtle styling.
 * Use when previewing a template without generation context.
 */

const MERGE_FIELD_STYLE =
  'background:#f1f5f9;color:#64748b;border:1px solid #e2e8f0;padding:0 4px;border-radius:4px;font-size:0.9em;font-family:inherit;'

/** Matches {{ ... }} (single expression, content may not contain '}}') */
const HANDLEBARS_EXPR_REGEX = /\{\{([^}]+)\}\}/g

/**
 * Replace Handlebars merge patterns (e.g. {{data.invoiceNumber}}, {{data.renter.name}})
 * with a styled span showing the expression as placeholder text.
 * Block helpers like {{#each}} are replaced with a short placeholder.
 */
export function replaceMergeFieldsWithPlaceholders(html: string): string {
  if (!html || typeof html !== 'string') return html
  return html.replace(HANDLEBARS_EXPR_REGEX, (_match, inner: string) => {
    const trimmed = inner.trim()
    let label = trimmed
    if (trimmed.startsWith('#each ')) label = `each ${trimmed.slice(6).trim()}`
    else if (trimmed.startsWith('#if ')) label = `if ${trimmed.slice(4).trim()}`
    else if (trimmed.startsWith('else') || trimmed === '/if' || trimmed === '/each') label = trimmed
    else if (trimmed.startsWith('/')) label = trimmed
    return `<span class="template-preview-merge-field" style="${MERGE_FIELD_STYLE}">${escapeHtml(label)}</span>`
  })
}

function escapeHtml(text: string): string {
  return text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;')
}
