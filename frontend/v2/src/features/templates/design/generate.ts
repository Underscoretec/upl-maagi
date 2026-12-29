import { foregroundFor, parseHex } from '@/lib/brand'
import { designComment } from './embed'
import type { LocalText, Section, SectionOf, TemplateDesign, Theme } from './model'
import { fieldOf, type ColumnDef, type DocSpec, type FieldDef, type FieldFormat } from './spec'

/*
 * Design → the Handlebars HTML the backend renders. Everything the agency
 * typed is escaped; data comes in only through {{…}} expressions the generator
 * writes itself, so a design cannot inject markup or template code.
 *
 * Document wording (headings, "Made in … on …") is part of the document, in
 * both of its languages, so it lives here and in the specs, not in the app's
 * locale files: an English screen still makes French documents.
 */

export const WORDING = {
  amountInWords: { en: 'Amount in words:', fr: 'Arrêté la présente à la somme de :' },
  madeIn: { en: 'Made in', fr: 'Fait à' },
  on: { en: 'on', fr: 'le' },
  taxId: { en: 'Tax ID', fr: 'N° contribuable' },
  noLines: { en: 'No lines', fr: 'Aucune ligne' },
  subtotal: { en: 'Subtotal', fr: 'Sous-total' },
  payment: { en: 'Payment details', fr: 'Modalités de paiement' },
  account: { en: 'Account', fr: 'Compte' },
  iban: { en: 'IBAN', fr: 'IBAN' },
  rib: { en: 'RIB', fr: 'RIB' },
  swift: { en: 'SWIFT', fr: 'SWIFT' },
  agency: { en: 'The agency', fr: "L'agence" },
  signature: { en: 'Signature', fr: 'Signature' },
} satisfies Record<string, LocalText>

const FONT_STACKS: Record<Theme['font'], string> = {
  sans: "'Helvetica Neue', Helvetica, Arial, 'Liberation Sans', sans-serif",
  serif: "Georgia, 'Times New Roman', 'Liberation Serif', serif",
  humanist: "'Segoe UI', 'Noto Sans', 'DejaVu Sans', Verdana, sans-serif",
  mono: "'DejaVu Sans Mono', 'Liberation Mono', Menlo, monospace",
}

const SPACING: Record<Theme['density'], number> = { compact: 8, normal: 14, airy: 22 }
const FALLBACK_ACCENT = '#1F4E79'

/**
 * Escapes typed text for HTML; braces too, so Handlebars reads nothing into
 * it, and "=", ":" and "/" so a typed "onload=", "javascript:" or "/etc/"
 * cannot trip the backend's template security check (security_validator.go).
 */
export function escapeText(value: string): string {
  return value
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;')
    .replace(/\{/g, '&#123;')
    .replace(/\}/g, '&#125;')
    .replace(/=/g, '&#61;')
    .replace(/:/g, '&#58;')
    .replace(/\//g, '&#47;')
}

/** A value of the document, formatted like the backend does it. */
function valueExpr(
  path: string,
  format: FieldFormat,
  ctx: { currency: string; dateFormat: string },
): string {
  switch (format) {
    case 'money':
      return `<span class="nw">{{formatCurrency ${path} ${ctx.currency}}}</span>`
    case 'date':
      return `{{formatDate ${path} "${ctx.dateFormat}"}}`
    case 'percent':
      return `{{${path}}} %`
    case 'multiline':
      return `<span class="pre">{{${path}}}</span>`
    case 'amount':
      return `<span class="nw">{{${path}}}</span>`
    default:
      return `{{${path}}}`
  }
}

export interface GenerateContext {
  spec: DocSpec
  /** The agency's colours now, to pick readable ink on coloured bands. */
  brand?: {
    primary_color?: string | null
    secondary_color?: string | null
    accent_color?: string | null
  }
}

class Writer {
  readonly spec: DocSpec
  readonly theme: Theme
  private readonly fieldCtx: { currency: string; dateFormat: string }
  private readonly rowCtx: { currency: string; dateFormat: string }
  readonly accent: string
  readonly accentSoft: string
  readonly onAccent: string

  constructor(design: TemplateDesign, ctx: GenerateContext) {
    this.spec = ctx.spec
    this.theme = design.theme
    const currency = ctx.spec.currencyPath ?? '""'
    // Inside {{#each}} (and nested ones) the currency is read from the root.
    const rowCurrency = ctx.spec.currencyPath ? `@root.${ctx.spec.currencyPath}` : '""'
    this.fieldCtx = { currency, dateFormat: design.theme.dateFormat }
    this.rowCtx = { currency: rowCurrency, dateFormat: design.theme.dateFormat }

    const { colour, customColour } = design.theme
    const brandKey = colour === 'custom' ? null : (`${colour}_color` as const)
    const current = brandKey ? (ctx.brand?.[brandKey] ?? null) : customColour
    const rgb = parseHex(current) ?? parseHex(FALLBACK_ACCENT)!
    this.onAccent = foregroundFor(rgb)
    if (brandKey) {
      this.accent = `{{#if branding.${brandKey}}}{{branding.${brandKey}}}{{else}}${FALLBACK_ACCENT}{{/if}}`
      this.accentSoft = `{{#if branding.${brandKey}}}{{branding.${brandKey}}}1A{{else}}${FALLBACK_ACCENT}1A{{/if}}`
    } else {
      this.accent = customColour
      this.accentSoft = `${customColour}1A`
    }
  }

  /** A typed text: escaped, line breaks kept, {field} tokens turned into values. */
  rich(value: string): string {
    const parts: string[] = []
    let last = 0
    for (const match of value.matchAll(/\{([a-zA-Z][\w.]*)\}/g)) {
      const field = fieldOf(this.spec, match[1]!)
      if (!field) continue
      parts.push(escapeText(value.slice(last, match.index)))
      parts.push(valueExpr(field.path, field.format, this.fieldCtx))
      last = match.index! + match[0].length
    }
    parts.push(escapeText(value.slice(last)))
    return parts.join('').replace(/\r?\n/g, '<br>')
  }

  /** A text in the document's language, falling back to the default wording. */
  localized(
    text: LocalText | undefined,
    fallback: LocalText,
    render = (s: string) => this.rich(s),
  ) {
    const en = text?.en.trim() || fallback.en
    const fr = text?.fr.trim() || fallback.fr
    if (en === fr) return render(en)
    return `{{#if (eq language "fr")}}${render(fr)}{{else}}${render(en)}{{/if}}`
  }

  plain(text: LocalText) {
    return this.localized(text, text, escapeText)
  }

  field(def: FieldDef) {
    return valueExpr(def.path, def.format, this.fieldCtx)
  }

  cell(column: ColumnDef) {
    const value = valueExpr(column.path, column.format, this.rowCtx)
    return column.blankWhenEmpty ? `{{#if ${column.path}}}${value}{{/if}}` : value
  }

  /** A group's own total for a column, read from the parent item. */
  groupCell(column: ColumnDef, path: string) {
    return valueExpr(path, column.format, this.rowCtx)
  }

  /** Visible field definitions of a list of refs, in their order. */
  fields(refs: { key: string; visible: boolean }[]): FieldDef[] {
    return refs
      .filter((ref) => ref.visible)
      .map((ref) => fieldOf(this.spec, ref.key))
      .filter((def): def is FieldDef => !!def)
  }
}

function header(w: Writer, s: SectionOf<'header'>): string {
  const logo = `{{#if branding.logo_url}}<img class="logo" src="{{branding.logo_url}}" alt="" style="max-height:${s.logoHeight}px">{{/if}}`
  const lines = [
    s.showName ? `<div class="company">{{branding.company_name}}</div>` : '',
    s.showTagline
      ? `{{#if branding.company_tagline}}<div class="tagline">{{branding.company_tagline}}</div>{{/if}}`
      : '',
    s.showAddress
      ? `{{#if branding.company_address}}<div class="pre">{{branding.company_address}}</div>{{/if}}`
      : '',
    s.showContacts
      ? `<div class="contacts">{{#if branding.company_phone}}<span>{{branding.company_phone}}</span>{{/if}}{{#if branding.company_email}}<span>{{branding.company_email}}</span>{{/if}}{{#if branding.company_website}}<span>{{branding.company_website}}</span>{{/if}}</div>`
      : '',
    s.showTaxId
      ? `{{#if branding.tax_id}}<div>${w.plain(WORDING.taxId)} {{branding.tax_id}}</div>{{/if}}`
      : '',
  ].join('')
  const identity = `<div class="identity">${lines}</div>`
  if (s.layout === 'banner') {
    return `<header class="hd hd-banner">${logo}${identity}</header>`
  }
  if (s.layout === 'centered') return `<header class="hd hd-centered">${logo}${identity}</header>`
  if (s.layout === 'logoRight') return `<header class="hd hd-right">${identity}${logo}</header>`
  return `<header class="hd hd-left">${logo}${identity}</header>`
}

function metaList(w: Writer, defs: FieldDef[]): string {
  if (!defs.length) return ''
  const rows = defs
    .map(
      (def) =>
        `{{#if ${def.path}}}<div class="meta-row"><span class="label">${w.plain(def.label)}</span><span class="value">${w.field(def)}</span></div>{{/if}}`,
    )
    .join('')
  return `<div class="meta">${rows}</div>`
}

function title(w: Writer, s: SectionOf<'title'>): string {
  const text = w.localized(s.text, w.spec.title, escapeText)
  return `<section class="title title-${s.style} align-${s.align}"><h1>${text}</h1>${metaList(w, w.fields(s.meta))}</section>`
}

function details(w: Writer, s: SectionOf<'details'>): string {
  const defs = w.fields(s.fields)
  const heading = s.heading.en.trim() || s.heading.fr.trim() ? `<h2>${w.plain(s.heading)}</h2>` : ''
  const rows = defs
    .map(
      (def) =>
        `{{#if ${def.path}}}<div class="kv"><span class="label">${w.plain(def.label)}</span><span class="value">${w.field(def)}</span></div>{{/if}}`,
    )
    .join('')
  return `<section class="box box-${s.style} cols-${s.columns}">${heading}<div class="kvs">${rows}</div></section>`
}

const RIGHT_FORMATS: FieldFormat[] = ['money', 'amount', 'number', 'percent']

function table(w: Writer, s: SectionOf<'table'>): string {
  const def = w.spec.tables.find((t) => t.key === s.table)
  if (!def) return ''
  const columns = s.columns
    .filter((ref) => ref.visible)
    .map((ref) => def.columns.find((c) => c.key === ref.key))
    .filter((c): c is ColumnDef => !!c)
  if (!columns.length) return ''
  const align = (c: ColumnDef) =>
    ` class="${c.align ?? (RIGHT_FORMATS.includes(c.format) ? 'right' : 'left')}"`
  const head = columns.map((c) => `<th${align(c)}>${w.plain(c.label)}</th>`).join('')
  const cells = columns.map((c) => `<td${align(c)}>${w.cell(c)}</td>`).join('')
  const heading = s.heading.en.trim() || s.heading.fr.trim() ? `<h2>${w.plain(s.heading)}</h2>` : ''
  const empty = `<tr><td class="empty" colspan="${columns.length}">${w.plain(WORDING.noLines)}</td></tr>`
  let body: string
  if (def.group) {
    const { title, rows, totals } = def.group
    const groupTotals = totals
      ? `<tr class="subtotal">${columns
          .map((c, index) => {
            const path = totals[c.key]
            if (path) return `<td${align(c)}>${w.groupCell(c, path)}</td>`
            return index === 0 ? `<td>${w.plain(WORDING.subtotal)}</td>` : '<td></td>'
          })
          .join('')}</tr>`
      : ''
    body = `{{#each ${def.path}}}<tr class="group"><td colspan="${columns.length}">{{${title}}}</td></tr>{{#each ${rows}}}<tr>${cells}</tr>{{/each}}${groupTotals}{{else}}${empty}{{/each}}`
  } else {
    body = `{{#each ${def.path}}}<tr>${cells}</tr>{{else}}${empty}{{/each}}`
  }
  return `<section class="lines">${heading}<table class="tbl tbl-${s.style}"><thead><tr>${head}</tr></thead><tbody>${body}</tbody></table></section>`
}

function totals(w: Writer, s: SectionOf<'totals'>): string {
  const defs = w.fields(s.rows)
  const rows = defs
    .map((def, index) => {
      const last = index === defs.length - 1
      const strong = s.emphasiseLast && last
      const row = `<tr class="${strong ? 'grand' : ''}"><td>${w.plain(def.label)}</td><td class="right">${w.field(def)}</td></tr>`
      // A zero line (no penalties, nothing withheld) is left out; the last one always shows.
      return last ? row : `{{#if ${def.path}}}${row}{{/if}}`
    })
    .join('')
  const inWords = w.spec.inWords && fieldOf(w.spec, w.spec.inWords)
  const words =
    s.showInWords && inWords
      ? `{{#if ${inWords.path}}}<p class="words">${w.plain(WORDING.amountInWords)} <strong>{{${inWords.path}}}</strong></p>{{/if}}`
      : ''
  return `<section class="totals"><table class="sum">${rows}</table>${words}</section>`
}

function payment(w: Writer, s: SectionOf<'payment'>): string {
  const accounts = s.showAccounts
    ? `{{#if agency.collection.accounts}}<div class="accounts">{{#each agency.collection.accounts}}<p class="account">{{#if label}}<strong>{{label}}</strong>{{/if}}{{#if bank_name}}<span>{{bank_name}}</span>{{/if}}{{#if account_name}}<span>{{account_name}}</span>{{/if}}{{#if account_number}}<span>${w.plain(WORDING.account)} {{account_number}}</span>{{/if}}{{#if iban}}<span>${w.plain(WORDING.iban)} {{iban}}</span>{{/if}}{{#if rib}}<span>${w.plain(WORDING.rib)} {{rib}}</span>{{/if}}{{#if swift_code}}<span>${w.plain(WORDING.swift)} {{swift_code}}</span>{{/if}}{{#if phone}}<span>{{phone}}</span>{{/if}}</p>{{/each}}</div>{{/if}}`
    : ''
  const text =
    s.text.en.trim() || s.text.fr.trim()
      ? `<p class="text">${w.localized(s.text, { en: '', fr: '' })}</p>`
      : ''
  return `<section class="box box-outlined payment"><h2>${w.localized(s.heading, WORDING.payment, escapeText)}</h2>${accounts}${text}</section>`
}

function text(w: Writer, s: SectionOf<'text'>): string {
  if (!s.text.en.trim() && !s.text.fr.trim()) return ''
  const heading = s.heading.en.trim() || s.heading.fr.trim() ? `<h2>${w.plain(s.heading)}</h2>` : ''
  return `<section class="txt txt-${s.style}">${heading}<p>${w.localized(s.text, { en: '', fr: '' })}</p></section>`
}

function list(w: Writer, s: SectionOf<'list'>): string {
  const def = w.spec.lists.find((l) => l.key === s.list)
  if (!def) return ''
  const heading = s.heading.en.trim() || s.heading.fr.trim() ? `<h2>${w.plain(s.heading)}</h2>` : ''
  const itemTitle = def.titlePath
    ? `{{#if ${def.titlePath}}}<h3>{{${def.titlePath}}}</h3>{{/if}}`
    : ''
  return `<section class="clauses${s.numbered ? ' numbered' : ''}">${heading}{{#each ${def.path}}}<div class="clause">${itemTitle}<p class="pre">{{${def.bodyPath}}}</p></div>{{/each}}</section>`
}

function signature(w: Writer, s: SectionOf<'signature'>): string {
  const place = w.spec.place && fieldOf(w.spec, w.spec.place)
  const date = w.spec.date && fieldOf(w.spec, w.spec.date)
  const signer = w.spec.signer && fieldOf(w.spec, w.spec.signer)
  const placeDate =
    s.showPlaceDate && (place || date)
      ? `<p class="place">${place ? `{{#if ${place.path}}}${w.plain(WORDING.madeIn)} ${w.field(place)}{{/if}}` : ''}${date ? ` ${w.plain(WORDING.on)} ${w.field(date)}` : ''}</p>`
      : ''
  // Every box: its label, then the same room to sign (the stamp sits in it), then the line.
  const stamp = s.showStamp
    ? `{{#if branding.stamp_url}}<img class="stamp" src="{{branding.stamp_url}}" alt="">{{/if}}`
    : ''
  const box = (label: string, inside: string) =>
    `<div class="sig"><div class="sig-label">${label}</div><div class="sig-space">${inside}</div><div class="sig-line"></div></div>`
  const agencyLabel = `${w.localized(s.right, signer ? { en: '', fr: '' } : WORDING.agency, escapeText)}${signer ? `{{#if ${signer.path}}}<div>${w.field(signer)}</div>{{/if}}` : ''}`
  const boxes =
    s.layout === 'two'
      ? box(w.localized(s.left, WORDING.signature, escapeText), '') + box(agencyLabel, stamp)
      : box(agencyLabel, stamp)
  return `<section class="signature sig-${s.layout}">${placeDate}<div class="sig-row">${boxes}</div></section>`
}

function footer(w: Writer, s: SectionOf<'footer'>): string {
  const lines = [
    s.text.en.trim() || s.text.fr.trim()
      ? `<div>${w.localized(s.text, { en: '', fr: '' })}</div>`
      : '',
    s.showBrandFooter
      ? `{{#if branding.footer_text}}<div>{{branding.footer_text}}</div>{{/if}}`
      : '',
    s.showLegalLine ? `{{#if agency.legal.line}}<div>{{agency.legal.line}}</div>{{/if}}` : '',
    s.showContacts
      ? `<div class="contacts">{{#if branding.company_phone}}<span>{{branding.company_phone}}</span>{{/if}}{{#if branding.company_email}}<span>{{branding.company_email}}</span>{{/if}}{{#if branding.company_website}}<span>{{branding.company_website}}</span>{{/if}}</div>`
      : '',
  ].join('')
  return `<footer class="ft align-${s.align}${s.repeat ? ' ft-fixed' : ''}">${lines}</footer>`
}

function section(w: Writer, s: Section): string {
  if (!s.visible) return ''
  switch (s.kind) {
    case 'header':
      return header(w, s)
    case 'title':
      return title(w, s)
    case 'details':
      return details(w, s)
    case 'table':
      return table(w, s)
    case 'totals':
      return totals(w, s)
    case 'payment':
      return payment(w, s)
    case 'text':
      return text(w, s)
    case 'list':
      return list(w, s)
    case 'signature':
      return signature(w, s)
    case 'footer':
      return footer(w, s)
    case 'divider':
      return `<hr class="divider" style="margin:${s.space}px 0">`
    case 'pageBreak':
      return `<div class="page-break"></div>`
  }
}

function css(w: Writer, design: TemplateDesign): string {
  const t = design.theme
  const gap = SPACING[t.density]
  const radius = t.corners === 'rounded' ? 6 : 0
  return `
@page { margin: ${t.margin}mm; }
@media screen { body { padding: ${t.margin}mm; } }
* { box-sizing: border-box; margin: 0; padding: 0; }
html, body { background: #ffffff; }
body { font-family: ${FONT_STACKS[t.font]}; font-size: ${t.fontSize}pt; line-height: 1.45; color: ${t.textColour}; }
.pre { white-space: pre-line; }
.nw { white-space: nowrap; }
.right { text-align: right; } .left { text-align: left; } .center { text-align: center; }
.align-left { text-align: left; } .align-center { text-align: center; } .align-right { text-align: right; }
section, header { margin-bottom: ${gap}px; }
.hd, .title, .box, .totals, .signature, .account { break-inside: avoid; }
.payment, .txt { break-inside: auto; }
h2, h3 { break-after: avoid; }
h1 { font-size: 1.9em; line-height: 1.15; letter-spacing: 0.01em; }
h2 { font-size: 1.05em; margin-bottom: ${Math.round(gap / 2)}px; color: ${w.accent}; text-transform: uppercase; letter-spacing: 0.04em; }
h3 { font-size: 1em; margin-bottom: 4px; }
.label { color: #5b6472; }
.hd { display: flex; align-items: flex-start; gap: ${gap}px; padding-bottom: ${gap}px; border-bottom: 2px solid ${w.accent}; }
.hd-right { justify-content: space-between; } .hd-right .identity { text-align: left; }
.hd-left .identity { margin-left: auto; text-align: right; }
.hd-centered { flex-direction: column; align-items: center; text-align: center; }
.hd-banner { background: ${w.accent}; color: ${w.onAccent}; padding: ${gap}px; border: 0; border-radius: ${radius}px; align-items: center; }
.hd-banner .identity { margin-left: auto; text-align: right; } .hd-banner .label { color: inherit; }
.logo { display: block; max-width: 220px; object-fit: contain; }
.company { font-size: 1.35em; font-weight: 700; }
.hd-left .company, .hd-right .company, .hd-centered .company { color: ${w.accent}; }
.tagline { opacity: 0.8; }
.contacts span + span::before { content: " · "; }
.title h1 { color: ${w.accent}; }
.title-underline h1 { padding-bottom: 6px; border-bottom: 3px solid ${w.accent}; display: inline-block; }
.title-bar h1 { background: ${w.accent}; color: ${w.onAccent}; padding: ${Math.round(gap * 0.7)}px ${gap}px; border-radius: ${radius}px; display: block; }
.title-boxed h1 { border: 2px solid ${w.accent}; padding: ${Math.round(gap * 0.7)}px ${gap}px; border-radius: ${radius}px; display: block; }
.title.align-center h1, .title.align-right h1 { display: block; }
.meta { display: flex; flex-wrap: wrap; gap: 4px ${gap * 2}px; margin-top: ${Math.round(gap * 0.7)}px; }
.title.align-center .meta { justify-content: center; } .title.align-right .meta { justify-content: flex-end; }
.meta-row .label { margin-right: 6px; }
.meta-row .value { font-weight: 600; }
.box { padding: ${gap}px; border-radius: ${radius}px; }
.box-plain { padding: 0; }
.box-outlined { border: 1px solid #d5dae1; }
.box-shaded { background: ${w.accentSoft}; }
.box-accent { border-left: 4px solid ${w.accent}; background: ${w.accentSoft}; }
.kvs { display: grid; grid-template-columns: 1fr; gap: 3px ${gap * 2}px; }
.cols-2 .kvs { grid-template-columns: 1fr 1fr; }
.pair { display: grid; grid-template-columns: 1fr 1fr; gap: ${gap}px; margin-bottom: ${gap}px; break-inside: avoid; }
.pair > section { margin-bottom: 0; }
.pair .cols-2 .kvs { grid-template-columns: 1fr; }
.kv { display: flex; gap: 8px; } .kv .label { min-width: 38%; } .kv .value { font-weight: 600; }
.tbl { width: 100%; border-collapse: collapse; }
.tbl th, .tbl td { padding: ${Math.round(gap * 0.45)}px ${Math.round(gap * 0.6)}px; vertical-align: top; }
.tbl thead th { background: ${w.accent}; color: ${w.onAccent}; font-weight: 600; }
.tbl tr { break-inside: avoid; }
.tbl td.right, .tbl th.right, .sum td.right { white-space: nowrap; }
.tbl-lined tbody td { border-bottom: 1px solid #e2e6eb; }
.tbl-striped tbody tr:nth-child(even) td { background: ${w.accentSoft}; }
.tbl-grid th, .tbl-grid td { border: 1px solid #cfd5dc; }
.tbl-minimal thead th { background: transparent; color: ${w.accent}; border-bottom: 2px solid ${w.accent}; }
.tbl-minimal tbody td { border-bottom: 1px solid #eef0f3; }
.tbl .group td { font-weight: 700; color: ${w.accent}; border-bottom: 2px solid ${w.accent}; background: transparent; padding-top: ${gap}px; }
.tbl .subtotal td { font-weight: 700; background: ${w.accentSoft}; }
.tbl .empty { text-align: center; color: #5b6472; padding: ${gap}px; }
.totals { display: flex; flex-direction: column; align-items: flex-end; }
.sum { min-width: 55%; border-collapse: collapse; }
.sum td { padding: ${Math.round(gap * 0.4)}px ${Math.round(gap * 0.6)}px; border-bottom: 1px solid #e2e6eb; }
.sum .grand td { background: ${w.accent}; color: ${w.onAccent}; font-weight: 700; font-size: 1.1em; border: 0; }
.words { margin-top: ${Math.round(gap / 2)}px; max-width: 100%; text-align: right; }
.accounts { display: grid; gap: ${Math.round(gap * 0.35)}px; }
.account { padding: ${Math.round(gap * 0.35)}px ${Math.round(gap * 0.6)}px; background: ${w.accentSoft}; border-radius: ${radius}px; }
.account strong { margin-right: 8px; }
.account span + span::before { content: '\\00B7'; margin: 0 6px; color: #9aa3ae; }
.payment .text { margin-top: ${Math.round(gap / 2)}px; }
.txt-note p { color: #5b6472; font-style: italic; }
.txt-small p { font-size: 0.85em; color: #5b6472; }
.txt-callout { border-left: 4px solid ${w.accent}; background: ${w.accentSoft}; padding: ${gap}px; border-radius: ${radius}px; }
.clauses { counter-reset: clause; }
.clause { margin-bottom: ${Math.round(gap * 0.8)}px; break-inside: avoid; }
.numbered .clause h3::before { counter-increment: clause; content: counter(clause) ". "; }
.signature { margin-top: ${gap}px; }
.sig-row { display: flex; gap: ${gap * 2}px; align-items: flex-end; }
.sig-right .sig-row { justify-content: flex-end; } .sig-left .sig-row { justify-content: flex-start; }
.sig-two .sig-row { justify-content: space-between; }
.place { margin-bottom: 4px; text-align: right; }
.sig-left .place { text-align: left; }
.sig { width: 42%; text-align: center; }
.sig-label { font-weight: 600; }
.sig-space { height: 58px; display: flex; align-items: center; justify-content: center; }
.stamp { max-height: 56px; max-width: 150px; object-fit: contain; }
.sig-line { border-top: 1px solid #9aa3ae; margin-top: 4px; }
.ft { border-top: 1px solid #d5dae1; padding-top: 6px; font-size: 0.78em; color: #5b6472; margin-top: ${gap * 1.5}px; }
.ft-fixed { position: fixed; left: 0; right: 0; bottom: 0; background: #ffffff; margin: 0; }
/* The page's text sits in a table whose footer row (an invisible copy of the
   footer) repeats on every printed page: the text never runs under the footer. */
.sheet { width: 100%; border-collapse: collapse; }
.sheet > tbody > tr > td, .sheet > tfoot > tr > td { padding: 0; }
.ft-space { visibility: hidden; }
@media screen { .sheet > tfoot { display: none; } }
@media screen { .ft-fixed { position: static; margin-top: ${gap * 1.5}px; } }
.divider { border: 0; border-top: 1px solid #d5dae1; }
.page-break { break-after: page; height: 0; }
.wm { position: fixed; top: 42%; left: 0; right: 0; text-align: center; font-size: 72pt; font-weight: 700; color: ${w.accent}; opacity: ${t.watermark.opacity}; transform: rotate(-30deg); z-index: 0; pointer-events: none; }
main { position: relative; z-index: 1; }
`.trim()
}

/**
 * Two details boxes in a row sit side by side (renter and lease, owner and
 * property…): a one-page notice has no room for them one under the other.
 */
function pairDetails(parts: { kind: Section['kind']; html: string }[]): string {
  const out: string[] = []
  for (let i = 0; i < parts.length; i++) {
    const next = parts[i + 1]
    if (parts[i]!.kind === 'details' && next?.kind === 'details') {
      out.push(`<div class="pair">${parts[i]!.html}${next.html}</div>`)
      i++
    } else out.push(parts[i]!.html)
  }
  return out.join('\n')
}

/** The full HTML of a design, with the design itself kept in a comment. */
export function generateTemplate(design: TemplateDesign, ctx: GenerateContext): string {
  const w = new Writer(design, ctx)
  const footerSections = design.sections.filter((s) => s.kind === 'footer')
  const body = pairDetails(
    design.sections
      .filter((s) => s.kind !== 'footer')
      .map((s) => ({ kind: s.kind, html: section(w, s) }))
      .filter((part) => part.html),
  )
  const footers = footerSections.map((s) => section(w, s)).join('\n')
  const fixed = footerSections.map((s) => section(w, s)).find((html) => html.includes(' ft-fixed'))
  const watermark =
    design.theme.watermark.enabled &&
    (design.theme.watermark.text.en.trim() || design.theme.watermark.text.fr.trim())
      ? `<div class="wm">${w.plain(design.theme.watermark.text)}</div>`
      : ''
  return `<!DOCTYPE html>
${designComment(design)}
<html lang="{{language}}">
<head>
<meta charset="UTF-8">
<title>${w.localized(undefined, ctx.spec.title, escapeText)}</title>
<style>
${css(w, design)}
</style>
</head>
<body>
${watermark}
${fixed ? `<table class="sheet"><tfoot><tr><td>${fixed.replace(' ft-fixed', ' ft-space').replace('<footer ', '<footer aria-hidden="true" ')}</td></tr></tfoot><tbody><tr><td>` : ''}<main>
${body}
</main>${fixed ? '</td></tr></tbody></table>' : ''}
${footers}
</body>
</html>
`
}
