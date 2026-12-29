import type { Language, LocalText, TemplateDesign } from './model'

/*
 * What the designer knows about one kind of document: the data the backend
 * sends its template (field paths exactly as the assembler builds them), the
 * lists it can repeat, sample data for the preview, and the starting layouts.
 */

/**
 * money: an integer amount, printed with formatCurrency and the document's currency.
 * amount: an amount the backend already formatted ("350 000"); the currency is added.
 * date: a date the backend sends as ISO or DD/MM/YYYY, printed in the design's format.
 * text: anything else, printed as sent (including dates the backend writes out in words).
 */
export type FieldFormat = 'text' | 'multiline' | 'money' | 'amount' | 'date' | 'number' | 'percent'

export interface FieldDef {
  /** Stable key, used in designs and as the {token} in texts. */
  key: string
  /** Handlebars path from the root, e.g. data.tenant.name. */
  path: string
  label: LocalText
  format: FieldFormat
  /** For the field picker. */
  group: FieldGroup
}

export type FieldGroup =
  | 'document'
  | 'renter'
  | 'owner'
  | 'property'
  | 'lease'
  | 'amounts'
  | 'agency'
  | 'payment'
  | 'other'

/** A column of a repeated table; its path is read from each row (this.amount). */
export interface ColumnDef {
  key: string
  path: string
  label: LocalText
  format: FieldFormat
  align?: 'left' | 'right' | 'center'
  /** Left blank when empty or 0 (a debit column on a credit row). */
  blankWhenEmpty?: boolean
}

export interface TableDef {
  key: string
  /** The array, from the root: data.items. */
  path: string
  label: LocalText
  columns: ColumnDef[]
  /**
   * Rows grouped under a parent list (an owner statement's tenants by
   * property): `path` is then the parent array, `rows` the rows inside each.
   */
  group?: {
    /** The group's name, read from each parent item. */
    title: string
    rows: string
    /** Column key → the group's own total, read from the parent item. */
    totals?: Record<string, string>
  }
}

/** A repeated block of text (lease clauses…): a title and a body per item. */
export interface ListDef {
  key: string
  path: string
  label: LocalText
  titlePath?: string
  bodyPath: string
}

export type DocGroup = 'money' | 'leases' | 'letters' | 'operations' | 'messages'

export const PRESETS = ['classic', 'modern', 'bold', 'minimal'] as const
export type Preset = (typeof PRESETS)[number]

export interface DocSpec {
  /** The backend's document_type. */
  type: string
  /** The variant the backend asks for, when it is not "default". */
  variant?: string
  group: DocGroup
  title: LocalText
  /** Path of the currency code, for money fields. */
  currencyPath?: string
  fields: FieldDef[]
  tables: TableDef[]
  lists: ListDef[]
  /** Field keys offered as totals rows, in order. */
  totals: string[]
  /** Field key of the amount written in words. */
  inWords?: string
  /** Field keys for "Made in {place}, on {date}". */
  place?: string
  date?: string
  /** Field key of the signer's title. */
  signer?: string
  /** A starting design for a preset. */
  start: (preset: Preset) => TemplateDesign
  sample: Record<Language, Record<string, unknown>>
  /** What the backend adds at generation (document_number…), for the preview. */
  meta?: Record<string, unknown>
  /** Something an agency must know about this document (i18n key). */
  noteKey?: string
}

/** A text in both document languages. */
export const both = (en: string, fr: string): LocalText => ({ en, fr })

export function field(
  key: string,
  path: string,
  label: LocalText,
  format: FieldFormat,
  group: FieldGroup,
): FieldDef {
  return { key, path, label, format, group }
}

export function column(
  key: string,
  path: string,
  label: LocalText,
  format: FieldFormat = 'text',
  extra: Partial<Pick<ColumnDef, 'align' | 'blankWhenEmpty'>> = {},
): ColumnDef {
  return { key, path, label, format, ...extra }
}

/** The field of a spec, by key. */
export function fieldOf(spec: DocSpec, key: string): FieldDef | undefined {
  return spec.fields.find((field) => field.key === key)
}
