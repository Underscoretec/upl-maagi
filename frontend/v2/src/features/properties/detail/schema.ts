import { z } from 'zod'

import { PROPERTY_DOCUMENT_TYPES } from '../types'
import { MAX_DOCUMENT_BYTES } from './api'

// Messages are i18n keys; FormMessage translates them.
const V = 'properties.detail.documents.validation'

/** What the file picker offers: the documents agencies keep, and scans as images. */
export const DOCUMENT_ACCEPT = [
  '.pdf',
  '.doc',
  '.docx',
  '.xls',
  '.xlsx',
  '.csv',
  '.txt',
  '.jpg',
  '.jpeg',
  '.png',
  '.webp',
].join(',')

/**
 * The upload form. The backend requires the file and the type; the title
 * falls back to the file name. Type and size are checked here for the user's
 * sake only: the backend checks again.
 */
export const documentUploadSchema = z.object({
  file: z
    .custom<File | null>((value) => value === null || value instanceof File)
    .refine((file) => file instanceof File, { error: `${V}.fileRequired`, abort: true })
    .refine((file) => !file || file.size <= MAX_DOCUMENT_BYTES, { error: `${V}.fileTooBig` }),
  document_type: z.enum(PROPERTY_DOCUMENT_TYPES, { error: `${V}.typeRequired` }),
  title: z
    .string()
    .trim()
    .max(200, { error: `${V}.tooLong` }),
})

export type DocumentUploadInput = z.input<typeof documentUploadSchema>

export const EMPTY_DOCUMENT_UPLOAD: DocumentUploadInput = {
  file: null,
  // An invalid start: the user picks a type.
  document_type: '' as DocumentUploadInput['document_type'],
  title: '',
}

/** Where a failed upload's message comes from (never the backend's English text). */
export function documentUploadErrorKey(status: number, code: string): string {
  if (status === 403) return 'properties.detail.documents.errors.forbidden'
  if (status === 413) return `${V}.fileTooBig`
  if (code === 'network_error') return 'properties.detail.documents.errors.network'
  if (status === 400) return 'properties.detail.documents.errors.rejected'
  return 'properties.detail.documents.errors.generic'
}
