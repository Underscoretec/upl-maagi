import { z } from 'zod'

import { isApiError } from '@/lib/api'
import { parseAmount, toMinor } from './create/schema'
import { DEPOSIT_ACTIONS, TRANSFER_TYPES, type ApiLease, type CreateTransferPayload } from './types'

const E = 'leases.detail.transfers.errors'
const day = (value: string) => value.slice(0, 10)

export const transferSchema = (lease: ApiLease) => {
  const optionalAmount = z.string().refine((v) => !v.trim() || parseAmount(v) > 0, {
    error: `${E}.amount`,
  })
  return z.object({
    to_renter_id: z.string().min(1, { error: `${E}.renter` }),
    transfer_type: z.enum(TRANSFER_TYPES),
    deposit_action: z.enum(DEPOSIT_ACTIONS),
    new_rent: optionalAmount,
    fee: optionalAmount,
    effective_date: z
      .string()
      .refine((v) => v >= day(lease.start_date) && v <= day(lease.end_date), {
        error: `${E}.effective`,
      }),
    description: z
      .string()
      .trim()
      .min(1, { error: `${E}.required` })
      .max(500, { error: `${E}.tooLong` }),
  })
}
export type TransferValues = z.input<ReturnType<typeof transferSchema>>

export function toTransferPayload(v: TransferValues, currency: string): CreateTransferPayload {
  const money = (text: string) => ({ amount: toMinor(text, currency), currency })
  return {
    to_renter_id: v.to_renter_id,
    transfer_type: v.transfer_type,
    deposit_action: v.deposit_action,
    effective_date: v.effective_date,
    description: v.description.trim(),
    ...(v.new_rent.trim() ? { new_monthly_rent: money(v.new_rent) } : {}),
    ...(v.fee.trim() ? { transfer_fee: money(v.fee) } : {}),
  }
}

export function transferErrorKey(error: unknown): string {
  if (!isApiError(error)) return `${E}.generic`
  if (error.status === 400 || error.status === 404) return `${E}.changed`
  if (error.status === 403) return `${E}.forbidden`
  if (error.code === 'network_error') return `${E}.network`
  return `${E}.generic`
}
