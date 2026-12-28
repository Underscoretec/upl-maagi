import { z } from 'zod'

import { PAYMENT_METHODS, type MarkPaidPayload, type SendInvoicePayload } from './types'

/** Send by email: to whom (the renter's address proposed) and a message. */
export const sendSchema = z.object({
  recipient: z
    .string()
    .trim()
    .min(1, { error: 'invoices.validation.emailRequired' })
    .pipe(z.email({ error: 'invoices.validation.emailInvalid' })),
  message: z.string().trim().max(1000, { error: 'invoices.validation.tooLong' }),
})
export type SendValues = z.infer<typeof sendSchema>

export const toSendPayload = (v: SendValues): SendInvoicePayload => ({
  recipient_email: v.recipient,
  ...(v.message ? { message: v.message } : {}),
})

/** Mark paid: how it was paid and the payment's reference. */
export const markPaidSchema = z.object({
  method: z.enum(PAYMENT_METHODS),
  reference: z.string().trim().max(100, { error: 'invoices.validation.referenceTooLong' }),
})
export type MarkPaidValues = z.infer<typeof markPaidSchema>

export const toMarkPaidPayload = (v: MarkPaidValues): MarkPaidPayload => ({
  payment_method: v.method,
  ...(v.reference ? { payment_reference: v.reference } : {}),
})
