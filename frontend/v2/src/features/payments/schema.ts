import { z } from 'zod'

import { parseAmount, toMinor } from '@/features/leases/create/schema'
import { currencyDigits } from '@/features/properties/create/units'
import type { RecordPaymentPayload } from './types'

const always = { when: () => true }

function isAmount(text: string, currency: string) {
  const n = parseAmount(text)
  if (!Number.isFinite(n) || n <= 0) return false
  const digits = currencyDigits(currency)
  return Math.abs(n * 10 ** digits - Math.round(n * 10 ** digits)) < 1e-6
}

/** Record a payment: amount, how, where it arrived, when, and the cheque's details. */
export function recordPaymentSchema(currency: string, today: string) {
  return z
    .object({
      amount: z.string().trim().min(1, { error: 'payments.validation.amountRequired' }),
      method: z.string().min(1, { error: 'payments.validation.methodRequired' }),
      collection_account_id: z.string(),
      paid_at: z.string().min(1, { error: 'payments.validation.dateRequired' }),
      receipt_ref: z.string().trim().max(100, { error: 'payments.validation.tooLong' }),
      cheque_bank: z.string().trim().max(100, { error: 'payments.validation.tooLong' }),
      cheque_number: z.string().trim().max(50, { error: 'payments.validation.tooLong' }),
      notes: z.string().trim().max(500, { error: 'payments.validation.tooLong' }),
      generate_receipt: z.boolean(),
      /** Set by the dialog: the chosen method is a cheque. */
      cheque: z.boolean(),
    })
    .superRefine((v, ctx) => {
      const issue = (path: string, message: string) =>
        ctx.addIssue({ code: 'custom', path: [path], message })
      if (v.amount && !isAmount(v.amount, currency))
        issue('amount', 'payments.validation.amountInvalid')
      if (v.paid_at > today) issue('paid_at', 'payments.validation.dateFuture')
      if (v.cheque && !v.cheque_bank) issue('cheque_bank', 'payments.validation.chequeBankRequired')
      if (v.cheque && !v.cheque_number)
        issue('cheque_number', 'payments.validation.chequeNumberRequired')
    }, always)
}
export type RecordPaymentValues = z.infer<ReturnType<typeof recordPaymentSchema>>

export function toRecordPaymentPayload(
  v: RecordPaymentValues,
  ctx: { clientId: string; leaseId?: string; invoiceId?: string; currency: string },
): RecordPaymentPayload {
  return {
    client_id: ctx.clientId,
    ...(ctx.invoiceId ? { invoice_id: ctx.invoiceId } : {}),
    ...(ctx.leaseId ? { lease_id: ctx.leaseId } : {}),
    amount: { amount: toMinor(v.amount, ctx.currency), currency: ctx.currency },
    method: v.method,
    ...(v.receipt_ref ? { receipt_ref: v.receipt_ref } : {}),
    ...(v.notes ? { description: v.notes } : {}),
    paid_at: `${v.paid_at}T00:00:00Z`,
    generate_receipt: v.generate_receipt,
    ...(v.collection_account_id ? { collection_account_id: v.collection_account_id } : {}),
    ...(v.cheque ? { cheque_bank: v.cheque_bank, cheque_number: v.cheque_number } : {}),
  }
}
