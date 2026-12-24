import { z } from 'zod'

import { isApiError } from '@/lib/api'

const E = 'leases.detail.sign.errors'

export const MAX_CONTRACT_BYTES = 10 * 1024 * 1024
const CONTRACT_TYPES = ['application/pdf', 'image/jpeg', 'image/png']
export const CONTRACT_ACCEPT = CONTRACT_TYPES.join(',')

/** What can be shown before sending: only the types the upload takes. */
export function contractPreviewKind(file: File) {
  if (!CONTRACT_TYPES.includes(file.type) || !file.size) return null
  return file.type === 'application/pdf' ? 'pdf' : 'image'
}

/** Checked here for the user's sake only: the backend checks again. */
export const signLeaseSchema = z.object({
  file: z
    .custom<File | null>((value) => value === null || value instanceof File)
    .refine((file) => file instanceof File, { error: `${E}.fileRequired`, abort: true })
    .refine((file) => !file || CONTRACT_TYPES.includes(file.type), {
      error: `${E}.fileType`,
      abort: true,
    })
    .refine((file) => !file || file.size > 0, { error: `${E}.fileEmpty`, abort: true })
    .refine((file) => !file || file.size <= MAX_CONTRACT_BYTES, { error: `${E}.fileTooBig` }),
})

/** The lease stopped being signable while the dialog was open. */
export class NotSignableError extends Error {}

export function signErrorKey(error: unknown): string {
  if (error instanceof NotSignableError) return `${E}.alreadySigned`
  if (!isApiError(error)) return `${E}.generic`
  if (error.status === 409) return `${E}.alreadySigned`
  if (error.status === 403) return `${E}.forbidden`
  if (error.status === 413) return `${E}.fileTooBig`
  if (error.code === 'network_error') return `${E}.network`
  return `${E}.generic`
}

export function activateErrorKey(error: unknown): string {
  const A = 'leases.detail.activate.errors'
  if (!isApiError(error)) return `${A}.generic`
  if (error.code === 'LEASE_FIRST_PAYMENT_NOT_COLLECTED') return `${A}.firstPayment`
  if (error.status === 403) return `${A}.forbidden`
  if (error.code === 'network_error') return `${A}.network`
  return `${A}.generic`
}
