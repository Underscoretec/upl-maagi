import {
  DESIGN_VERSION,
  emptyText,
  newSectionId,
  type LocalText,
  type Section,
  type SectionOf,
  type TemplateDesign,
  type Theme,
} from './model'
import type { Preset } from './spec'

/*
 * The four starting looks every designed document can begin from. A document
 * spec chooses its sections; the preset decides how they look.
 */

export const PRESET_THEMES: Record<Preset, Theme> = {
  classic: {
    font: 'serif',
    fontSize: 10,
    colour: 'primary',
    customColour: '#1F4E79',
    textColour: '#1F2328',
    density: 'normal',
    corners: 'square',
    margin: 15,
    dateFormat: 'DD/MM/YYYY',
    watermark: { enabled: false, text: emptyText(), opacity: 0.08 },
  },
  modern: {
    font: 'sans',
    fontSize: 10,
    colour: 'primary',
    customColour: '#1F4E79',
    textColour: '#1F2328',
    density: 'normal',
    corners: 'rounded',
    margin: 14,
    dateFormat: 'DD/MM/YYYY',
    watermark: { enabled: false, text: emptyText(), opacity: 0.08 },
  },
  bold: {
    font: 'humanist',
    fontSize: 10,
    colour: 'primary',
    customColour: '#1F4E79',
    textColour: '#111827',
    density: 'airy',
    corners: 'rounded',
    margin: 12,
    dateFormat: 'DD/MM/YYYY',
    watermark: { enabled: false, text: emptyText(), opacity: 0.08 },
  },
  minimal: {
    font: 'sans',
    fontSize: 9.5,
    colour: 'primary',
    customColour: '#1F4E79',
    textColour: '#1F2328',
    density: 'compact',
    corners: 'square',
    margin: 16,
    dateFormat: 'DD/MM/YYYY',
    watermark: { enabled: false, text: emptyText(), opacity: 0.08 },
  },
}

const refs = (keys: string[]) => keys.map((key) => ({ key, visible: true }))

/** Section builders with the preset's look; specs pass what is theirs. */
export function sectionsFor(preset: Preset) {
  const box = { classic: 'outlined', modern: 'shaded', bold: 'accent', minimal: 'plain' } as const
  const titleStyle = {
    classic: 'underline',
    modern: 'plain',
    bold: 'bar',
    minimal: 'plain',
  } as const
  const tableStyle = {
    classic: 'grid',
    modern: 'striped',
    bold: 'lined',
    minimal: 'minimal',
  } as const
  const headerLayout = {
    classic: 'logoLeft',
    modern: 'logoLeft',
    bold: 'banner',
    minimal: 'logoRight',
  } as const

  return {
    header: (): SectionOf<'header'> => ({
      id: newSectionId('header'),
      kind: 'header',
      visible: true,
      layout: headerLayout[preset],
      logoHeight: preset === 'minimal' ? 40 : 56,
      showName: true,
      showTagline: preset !== 'minimal',
      showAddress: true,
      showContacts: true,
      showTaxId: preset === 'classic',
    }),
    title: (meta: string[], align: 'left' | 'center' | 'right' = 'left'): SectionOf<'title'> => ({
      id: newSectionId('title'),
      kind: 'title',
      visible: true,
      text: emptyText(),
      style: titleStyle[preset],
      align: preset === 'classic' ? 'center' : align,
      meta: refs(meta),
    }),
    details: (heading: LocalText, fields: string[], columns: 1 | 2 = 1): SectionOf<'details'> => ({
      id: newSectionId('details'),
      kind: 'details',
      visible: true,
      heading,
      style: box[preset],
      columns,
      fields: refs(fields),
    }),
    table: (
      tableKey: string,
      columns: string[],
      heading: LocalText = emptyText(),
    ): SectionOf<'table'> => ({
      id: newSectionId('table'),
      kind: 'table',
      visible: true,
      table: tableKey,
      heading,
      style: tableStyle[preset],
      columns: refs(columns),
    }),
    totals: (rows: string[], showInWords = true): SectionOf<'totals'> => ({
      id: newSectionId('totals'),
      kind: 'totals',
      visible: true,
      rows: refs(rows),
      emphasiseLast: true,
      showInWords,
    }),
    payment: (): SectionOf<'payment'> => ({
      id: newSectionId('payment'),
      kind: 'payment',
      visible: true,
      heading: emptyText(),
      showAccounts: true,
      text: emptyText(),
    }),
    text: (
      text: LocalText,
      heading: LocalText = emptyText(),
      style: SectionOf<'text'>['style'] = 'normal',
    ): SectionOf<'text'> => ({
      id: newSectionId('text'),
      kind: 'text',
      visible: true,
      heading,
      text,
      style,
    }),
    list: (listKey: string, heading: LocalText = emptyText()): SectionOf<'list'> => ({
      id: newSectionId('list'),
      kind: 'list',
      visible: true,
      list: listKey,
      heading,
      numbered: true,
    }),
    signature: (
      layout: SectionOf<'signature'>['layout'] = 'right',
      left: LocalText = emptyText(),
      right: LocalText = emptyText(),
    ): SectionOf<'signature'> => ({
      id: newSectionId('signature'),
      kind: 'signature',
      visible: true,
      layout,
      showPlaceDate: true,
      showStamp: true,
      left,
      right,
    }),
    footer: (): SectionOf<'footer'> => ({
      id: newSectionId('footer'),
      kind: 'footer',
      visible: true,
      showBrandFooter: true,
      showLegalLine: true,
      showContacts: preset === 'minimal',
      text: emptyText(),
      align: 'center',
      repeat: true,
    }),
  }
}

export function design(documentType: string, preset: Preset, sections: Section[]): TemplateDesign {
  return {
    version: DESIGN_VERSION,
    documentType,
    theme: structuredClone(PRESET_THEMES[preset]),
    sections,
  }
}
