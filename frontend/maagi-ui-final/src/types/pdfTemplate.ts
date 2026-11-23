/**
 * PDF-based template layout schema.
 * Coordinates are stored as percentage of page width/height (0-100) for resolution independence.
 * When generating with PDF-lib, convert to PDF points (bottom-left origin, flip Y).
 */

export type PdfFieldType = 'text' | 'date' | 'number' | 'image'

export interface PdfFieldDef {
  id: string
  type: PdfFieldType
  name: string
  /** X position as percentage of page width (0-100) */
  x: number
  /** Y position as percentage of page height (0-100), from top */
  y: number
  /** Width as percentage of page width (0-100) */
  width: number
  /** Height as percentage of page height (0-100) */
  height: number
  /** Optional placeholder or default value for preview */
  placeholder?: string
  /** Font size for text fields (optional) */
  fontSize?: number
  /** Alignment for text: left, center, right */
  align?: 'left' | 'center' | 'right'
}

export interface PdfPageLayout {
  number: number
  fields: PdfFieldDef[]
}

export interface PdfTemplateLayout {
  pages: PdfPageLayout[]
}
