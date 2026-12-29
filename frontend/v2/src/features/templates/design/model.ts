import { z } from 'zod'

/*
 * A designed template: the theme and the ordered sections an agency chose in
 * the section designer. It is turned into the Handlebars HTML the backend
 * renders (generate.ts), and travels inside that HTML (embed.ts), so the
 * design can be opened again.
 */

export const LANGUAGES = ['en', 'fr'] as const
export type Language = (typeof LANGUAGES)[number]

const MAX_TEXT = 4000
const MAX_SHORT = 160

/** A text in each document language. Empty means "the default wording". */
export const localText = (max = MAX_TEXT) =>
  z.object({
    en: z.string().max(max, { error: 'templates.validation.tooLong' }),
    fr: z.string().max(max, { error: 'templates.validation.tooLong' }),
  })
export type LocalText = z.infer<ReturnType<typeof localText>>

const hex = z.string().regex(/^#[0-9a-fA-F]{6}$/, { error: 'templates.validation.colour' })

export const FONTS = ['sans', 'serif', 'mono', 'humanist'] as const
export const COLOUR_SOURCES = ['primary', 'secondary', 'accent', 'custom'] as const
export const DENSITIES = ['compact', 'normal', 'airy'] as const
export const CORNERS = ['square', 'rounded'] as const
export const DATE_FORMATS = ['DD/MM/YYYY', 'MM/DD/YYYY', 'YYYY-MM-DD'] as const

export const themeSchema = z.object({
  font: z.enum(FONTS),
  /** Base size in points. */
  fontSize: z.number().min(8).max(13),
  colour: z.enum(COLOUR_SOURCES),
  customColour: hex,
  /** Ink of the body text. */
  textColour: hex,
  density: z.enum(DENSITIES),
  corners: z.enum(CORNERS),
  /** Page margin in millimetres. */
  margin: z.number().min(5).max(30),
  dateFormat: z.enum(DATE_FORMATS),
  watermark: z.object({
    enabled: z.boolean(),
    text: localText(MAX_SHORT),
    opacity: z.number().min(0.03).max(0.3),
  }),
})
export type Theme = z.infer<typeof themeSchema>

export const HEADER_LAYOUTS = ['logoLeft', 'logoRight', 'centered', 'banner'] as const
export const TITLE_STYLES = ['plain', 'underline', 'bar', 'boxed'] as const
export const BOX_STYLES = ['plain', 'outlined', 'shaded', 'accent'] as const
export const ALIGNS = ['left', 'center', 'right'] as const
export const TABLE_STYLES = ['lined', 'striped', 'grid', 'minimal'] as const
export const SIGNATURE_LAYOUTS = ['right', 'left', 'two'] as const
export const TEXT_STYLES = ['normal', 'note', 'callout', 'small'] as const

/** A field shown in a details box, by its key in the document's field list. */
const fieldRef = z.object({ key: z.string().min(1), visible: z.boolean() })

const base = { id: z.string().min(1), visible: z.boolean() }

export const sectionSchema = z.discriminatedUnion('kind', [
  z.object({
    ...base,
    kind: z.literal('header'),
    layout: z.enum(HEADER_LAYOUTS),
    logoHeight: z.number().min(24).max(120),
    showName: z.boolean(),
    showTagline: z.boolean(),
    showAddress: z.boolean(),
    showContacts: z.boolean(),
    showTaxId: z.boolean(),
  }),
  z.object({
    ...base,
    kind: z.literal('title'),
    text: localText(MAX_SHORT),
    style: z.enum(TITLE_STYLES),
    align: z.enum(ALIGNS),
    /** The number and dates shown with the title (keys of the document's fields). */
    meta: z.array(fieldRef),
  }),
  z.object({
    ...base,
    kind: z.literal('details'),
    heading: localText(MAX_SHORT),
    style: z.enum(BOX_STYLES),
    columns: z.union([z.literal(1), z.literal(2)]),
    fields: z.array(fieldRef),
  }),
  z.object({
    ...base,
    kind: z.literal('table'),
    /** Which list of the document (most have one). */
    table: z.string().min(1),
    heading: localText(MAX_SHORT),
    style: z.enum(TABLE_STYLES),
    columns: z.array(fieldRef),
  }),
  z.object({
    ...base,
    kind: z.literal('totals'),
    rows: z.array(fieldRef),
    emphasiseLast: z.boolean(),
    showInWords: z.boolean(),
  }),
  z.object({
    ...base,
    kind: z.literal('payment'),
    heading: localText(MAX_SHORT),
    showAccounts: z.boolean(),
    text: localText(),
  }),
  z.object({
    ...base,
    kind: z.literal('text'),
    heading: localText(MAX_SHORT),
    text: localText(),
    style: z.enum(TEXT_STYLES),
  }),
  z.object({
    ...base,
    kind: z.literal('list'),
    /** Which repeated block of the document (lease clauses…). */
    list: z.string().min(1),
    heading: localText(MAX_SHORT),
    numbered: z.boolean(),
  }),
  z.object({
    ...base,
    kind: z.literal('signature'),
    layout: z.enum(SIGNATURE_LAYOUTS),
    showPlaceDate: z.boolean(),
    showStamp: z.boolean(),
    left: localText(MAX_SHORT),
    right: localText(MAX_SHORT),
  }),
  z.object({
    ...base,
    kind: z.literal('footer'),
    showBrandFooter: z.boolean(),
    showLegalLine: z.boolean(),
    showContacts: z.boolean(),
    text: localText(),
    align: z.enum(ALIGNS),
    /** Fixed at the bottom of every page. */
    repeat: z.boolean(),
  }),
  z.object({ ...base, kind: z.literal('divider'), space: z.number().min(0).max(40) }),
  z.object({ ...base, kind: z.literal('pageBreak') }),
])
export type Section = z.infer<typeof sectionSchema>
export type SectionKind = Section['kind']
export type SectionOf<K extends SectionKind> = Extract<Section, { kind: K }>

export const DESIGN_VERSION = 1

export const designSchema = z.object({
  version: z.literal(DESIGN_VERSION),
  documentType: z.string().min(1),
  theme: themeSchema,
  sections: z
    .array(sectionSchema)
    .min(1, { error: 'templates.validation.noSections' })
    .max(40, { error: 'templates.validation.tooManySections' }),
})
export type TemplateDesign = z.infer<typeof designSchema>

/** Sections a user can add more than once. */
export const REPEATABLE: readonly SectionKind[] = ['details', 'text', 'divider', 'pageBreak']

let seq = 0
/** A section id, unique within a design. */
export function newSectionId(kind: SectionKind): string {
  seq += 1
  return `${kind}-${Date.now().toString(36)}-${seq.toString(36)}`
}

export const emptyText = (): LocalText => ({ en: '', fr: '' })
