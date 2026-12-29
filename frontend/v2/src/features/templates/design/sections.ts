import {
  emptyText,
  newSectionId,
  REPEATABLE,
  type LocalText,
  type Section,
  type SectionKind,
} from './model'
import { sectionsFor } from './presets'
import type { DocSpec } from './spec'

/* Adding sections to a design, and naming them in the section list. */

const ALL_KINDS: SectionKind[] = [
  'header',
  'title',
  'details',
  'table',
  'totals',
  'payment',
  'text',
  'list',
  'signature',
  'footer',
  'divider',
  'pageBreak',
]

/** A section that can be added; tables and lists come one per list of the document. */
export interface AddableSection {
  kind: SectionKind
  /** The table or list it shows. */
  key?: string
  label?: LocalText
}

/** Whether this document has what the section shows. */
function applies(spec: DocSpec, kind: SectionKind): boolean {
  if (kind === 'totals') return spec.totals.length > 0
  if (kind === 'payment') return spec.group === 'money'
  return true
}

/**
 * The sections that can be added: repeatable ones always, a table or list for
 * each of the document's lists not shown yet, the others once.
 */
export function addableSections(spec: DocSpec, present: Section[]): AddableSection[] {
  const kinds = present.map((s) => s.kind)
  const out: AddableSection[] = []
  for (const kind of ALL_KINDS) {
    if (kind === 'table') {
      const shown = present.flatMap((s) => (s.kind === 'table' ? [s.table] : []))
      for (const table of spec.tables) {
        if (!shown.includes(table.key)) out.push({ kind, key: table.key, label: table.label })
      }
    } else if (kind === 'list') {
      const shown = present.flatMap((s) => (s.kind === 'list' ? [s.list] : []))
      for (const list of spec.lists) {
        if (!shown.includes(list.key)) out.push({ kind, key: list.key, label: list.label })
      }
    } else if (applies(spec, kind) && (REPEATABLE.includes(kind) || !kinds.includes(kind))) {
      out.push({ kind })
    }
  }
  return out
}

/** A new section of a kind, filled for this document (the modern look). */
export function newSection(spec: DocSpec, kind: SectionKind, key?: string): Section {
  const make = sectionsFor('modern')
  switch (kind) {
    case 'header':
      return make.header()
    case 'title':
      return make.title(
        spec.fields
          .filter((f) => f.group === 'document')
          .slice(0, 3)
          .map((f) => f.key),
      )
    case 'details':
      return make.details(emptyText(), [])
    case 'table': {
      const table = spec.tables.find((tb) => tb.key === key) ?? spec.tables[0]!
      return make.table(
        table.key,
        table.columns.map((c) => c.key),
        structuredClone(table.label),
      )
    }
    case 'totals':
      return make.totals(spec.totals)
    case 'payment':
      return make.payment()
    case 'text':
      return make.text(emptyText())
    case 'list': {
      const list = spec.lists.find((l) => l.key === key) ?? spec.lists[0]!
      return make.list(list.key, structuredClone(list.label))
    }
    case 'signature':
      return make.signature()
    case 'footer':
      return make.footer()
    case 'divider':
      return { id: newSectionId(kind), kind, visible: true, space: 8 }
    case 'pageBreak':
      return { id: newSectionId(kind), kind, visible: true }
  }
}

const pick = (text: { en: string; fr: string }, locale: string) =>
  (locale.startsWith('fr') ? text.fr || text.en : text.en || text.fr).trim()

/** A second line for the section list, so two boxes can be told apart. */
export function sectionSubtitle(spec: DocSpec, section: Section, locale: string): string {
  switch (section.kind) {
    case 'details':
      return pick(section.heading, locale)
    case 'text': {
      const heading = pick(section.heading, locale)
      if (heading) return heading
      const body = pick(section.text, locale)
      return body.length > 40 ? `${body.slice(0, 40)}…` : body
    }
    case 'table': {
      const table = spec.tables.find((t) => t.key === section.table)
      return table ? pick(table.label, locale) : ''
    }
    case 'list': {
      const list = spec.lists.find((l) => l.key === section.list)
      return list ? pick(list.label, locale) : ''
    }
    default:
      return ''
  }
}
