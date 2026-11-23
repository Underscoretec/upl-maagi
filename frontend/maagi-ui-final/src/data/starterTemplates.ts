/**
 * Predesigned starter templates for the canvas editor.
 * User can choose "Start from scratch" or a starter to begin with a layout.
 */
export type StarterPresetId = 'blank' | 'invoice-simple' | 'invoice-table' | 'statement-simple'

export interface StarterTemplateOption {
  id: StarterPresetId
  name: string
  description: string
  /** Document types this starter is relevant for (empty = all) */
  documentTypes?: string[]
}

export const STARTER_TEMPLATES: StarterTemplateOption[] = [
  {
    id: 'blank',
    name: 'Blank canvas',
    description: 'Start from an empty canvas and add your own layout.',
    documentTypes: [],
  },
  {
    id: 'invoice-simple',
    name: 'Invoice – Simple',
    description: 'Header, dates, bill-to, and total. Good for a single rent line.',
    documentTypes: ['invoice'],
  },
  {
    id: 'invoice-table',
    name: 'Invoice – With table',
    description: 'Simple layout plus an items table for line items.',
    documentTypes: ['invoice'],
  },
  {
    id: 'statement-simple',
    name: 'Statement – Simple',
    description: 'Title, period, property, tenant, and balance due.',
    documentTypes: ['statement'],
  },
]

export function getStartersForDocumentType(documentType: string): StarterTemplateOption[] {
  return STARTER_TEMPLATES.filter(
    (s) => s.id === 'blank' || !s.documentTypes?.length || s.documentTypes.includes(documentType),
  )
}
