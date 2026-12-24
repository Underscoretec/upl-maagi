import { z } from 'zod'

import { isAmount, toMinor } from '@/features/leases/create/schema'
import { PAYMENT_CHANNELS } from '@/features/owners/types'
import {
  BATCH_METHODS,
  REVIEW_CATEGORIES,
  REVIEW_OUTCOMES,
  REVIEW_PAYOUT_METHODS,
  reviewIsCost,
  reviewNeedsOwner,
  DESTINATION_KINDS,
  DISBURSEMENT_METHODS,
  MOBILE_MONEY_PROVIDERS,
  PAYEE_TYPES,
  type DestinationKind,
  type PayeeType,
} from './types'

// Messages are i18n keys; FormMessage translates them.

/* ---------------- New disbursement ---------------- */

/** Tax authority and "other" have no record to pick: a name is typed. */
export const isNamedPayee = (type: PayeeType) => type === 'tax_authority' || type === 'other'

/** A payment by hand needs no account; a transfer goes into one. */
export const methodNeedsAccount = (method: string) =>
  method === 'bank_transfer' || method === 'mobile_money' || method === 'wire_swift'

/** What the form cannot know by itself: the money behind the payee, loaded by the dialog. */
export interface DisbursementContext {
  currency: string
  /** The owner's available funds (minor units), once loaded; null for other payees. */
  ownerAvailable: number | null
  /** The owner owes the agency: nothing can be paid now. */
  ownerOwes: boolean
  /** The agency's funds for advances (minor units); null when unknown (the server still checks). */
  agencyAvailable: number | null
}

export const disbursementFormSchema = (ctx: DisbursementContext) =>
  z
    .object({
      payee_type: z.enum(PAYEE_TYPES),
      payee_id: z.string(),
      payee_name: z.string().max(200, { error: 'payouts.new.validation.nameTooLong' }),
      amount: z.string(),
      bill_ids: z.array(z.string()),
      /** Owner paid more than available: pay what is available, or add an agency advance. */
      shortfall: z.enum(['', 'available', 'advance']),
      method: z.enum(DISBURSEMENT_METHODS),
      /** '' = no account: paid by hand. */
      destination_id: z.string(),
      notes: z.string().max(500, { error: 'payouts.new.validation.notesTooLong' }),
    })
    .superRefine((v, c) => {
      const issue = (path: string, message: string) =>
        c.addIssue({ code: 'custom', path: [path], message })

      // Step 1: who.
      if (isNamedPayee(v.payee_type)) {
        if (!v.payee_name.trim()) issue('payee_name', 'payouts.new.validation.nameRequired')
      } else if (!v.payee_id) {
        issue('payee_id', 'payouts.new.validation.payeeRequired')
      }

      // Step 2: how much, and into what.
      if (v.payee_type === 'vendor') {
        if (v.bill_ids.length === 0) issue('bill_ids', 'payouts.new.validation.billsRequired')
      } else if (v.payee_type === 'owner' && ctx.ownerOwes) {
        issue('amount', 'payouts.new.validation.ownerOwes')
      } else if (!isAmount(v.amount, ctx.currency)) {
        issue('amount', 'payouts.new.validation.amountInvalid')
      } else if (v.payee_type === 'owner' && ctx.ownerAvailable !== null) {
        const shortfall = toMinor(v.amount, ctx.currency) - Math.max(ctx.ownerAvailable, 0)
        if (shortfall > 0) {
          if (v.shortfall !== 'advance')
            issue('shortfall', 'payouts.new.validation.shortfallChoice')
          else if (ctx.agencyAvailable !== null && shortfall > ctx.agencyAvailable)
            issue('shortfall', 'payouts.new.validation.agencyShort')
        }
      }
      if (v.payee_type === 'other' && v.notes.trim().length < 3)
        issue('notes', 'payouts.new.validation.reasonRequired')
      if (methodNeedsAccount(v.method) && !v.destination_id)
        issue('destination_id', 'payouts.new.validation.accountRequired')
    })

export type DisbursementFormValues = z.input<ReturnType<typeof disbursementFormSchema>>

export const DISBURSEMENT_STEPS = ['payee', 'amount', 'review'] as const
export type DisbursementStep = (typeof DISBURSEMENT_STEPS)[number]

/** The fields each step checks before moving on. */
export const DISBURSEMENT_STEP_FIELDS: Record<DisbursementStep, (keyof DisbursementFormValues)[]> =
  {
    payee: ['payee_id', 'payee_name'],
    amount: ['amount', 'bill_ids', 'shortfall', 'destination_id', 'notes'],
    review: ['notes'],
  }

export const emptyDisbursement = (payeeType: PayeeType = 'owner'): DisbursementFormValues => ({
  payee_type: payeeType,
  payee_id: '',
  payee_name: '',
  amount: '',
  bill_ids: [],
  shortfall: '',
  method: 'cash',
  destination_id: '',
  notes: '',
})

/* ---------------- New payment destination ---------------- */

/**
 * The details each kind carries, as the backend reads them
 * (financial/domain/payment_destination.go *Details): a key it does not read
 * is dropped, a missing required one refused with missing_<key>.
 */
export interface DestinationField {
  key: string
  required: boolean
  input: 'text' | 'phone' | 'textarea' | 'provider'
  /** Prefilled with the payee's name. */
  payeeName?: boolean
}

export const DESTINATION_FIELDS: Record<DestinationKind, DestinationField[]> = {
  bank_transfer: [
    { key: 'bank_name', required: true, input: 'text' },
    { key: 'account_name', required: true, input: 'text', payeeName: true },
    { key: 'account_number', required: true, input: 'text' },
    { key: 'iban', required: false, input: 'text' },
    { key: 'swift_code', required: false, input: 'text' },
    { key: 'routing_number', required: false, input: 'text' },
  ],
  mobile_money: [
    { key: 'provider', required: true, input: 'provider' },
    { key: 'phone', required: true, input: 'phone' },
    { key: 'account_name', required: true, input: 'text', payeeName: true },
  ],
  cash_pickup: [
    { key: 'pickup_location', required: true, input: 'text' },
    { key: 'contact_name', required: true, input: 'text', payeeName: true },
    { key: 'contact_phone', required: false, input: 'phone' },
  ],
  check_to_payee: [
    { key: 'payable_to', required: true, input: 'text', payeeName: true },
    { key: 'mailing_address', required: true, input: 'textarea' },
  ],
  wire_swift: [
    { key: 'bank_name', required: true, input: 'text' },
    { key: 'account_name', required: true, input: 'text', payeeName: true },
    { key: 'account_number', required: true, input: 'text' },
    { key: 'swift_code', required: true, input: 'text' },
    { key: 'intermediary_bank', required: false, input: 'text' },
  ],
  other: [{ key: 'description', required: true, input: 'textarea' }],
}

export const destinationFormSchema = z
  .object({
    destination_kind: z.enum(DESTINATION_KINDS),
    display_label: z
      .string()
      .trim()
      .min(1, { error: 'payouts.destination.validation.labelRequired' })
      .max(100, { error: 'payouts.destination.validation.tooLong' }),
    is_primary: z.boolean(),
    details: z.record(
      z.string(),
      z.string().max(200, { error: 'payouts.destination.validation.tooLong' }),
    ),
  })
  .superRefine((v, c) => {
    for (const field of DESTINATION_FIELDS[v.destination_kind]) {
      if (field.required && !(v.details[field.key] ?? '').trim())
        c.addIssue({
          code: 'custom',
          path: ['details', field.key],
          message: 'payouts.destination.validation.required',
        })
    }
  })

export type DestinationFormValues = z.input<typeof destinationFormSchema>

export function defaultDetails(kind: DestinationKind, payeeName = ''): Record<string, string> {
  const details: Record<string, string> = {}
  for (const field of DESTINATION_FIELDS[kind]) {
    details[field.key] =
      field.input === 'provider' ? MOBILE_MONEY_PROVIDERS[0] : field.payeeName ? payeeName : ''
  }
  return details
}

export const emptyDestination = (
  kind: DestinationKind = 'bank_transfer',
  payeeName = '',
): DestinationFormValues => ({
  destination_kind: kind,
  display_label: '',
  is_primary: false,
  details: defaultDetails(kind, payeeName),
})

/** Only the kind's own detail keys, trimmed and without empty optional ones. */
export function destinationDetails(v: DestinationFormValues): Record<string, string> {
  const details: Record<string, string> = {}
  for (const field of DESTINATION_FIELDS[v.destination_kind]) {
    const value = (v.details[field.key] ?? '').trim()
    if (value) details[field.key] = value
  }
  return details
}

/* ---------------- Prepare a batch ---------------- */

export const batchPlanSchema = (currency: string) =>
  z.object({
    notes: z.string().max(200, { error: 'payouts.plan.validation.notesTooLong' }),
    rows: z
      .array(
        z.object({
          owner_id: z.string(),
          amount: z.string().refine((v) => isAmount(v, currency), {
            error: 'payouts.plan.validation.amountInvalid',
          }),
          method: z.enum(BATCH_METHODS),
        }),
      )
      .min(1, { error: 'payouts.plan.validation.empty' }),
  })

export type BatchPlanValues = z.input<ReturnType<typeof batchPlanSchema>>

/* ---------------- Payables ---------------- */

/** The status actions that ask for something: a bank reference, or a reason. */
export type DisbursementPromptAction = 'mark_deposited' | 'confirm' | 'cancel' | 'fail'
export const needsReference = (action: DisbursementPromptAction) =>
  action === 'mark_deposited' || action === 'confirm'

/** Record as sent / paid (a reference), cancel / fail (a reason): one required text. */
export const disbursementActionSchema = (action: DisbursementPromptAction) =>
  z.object({
    text: z
      .string()
      .trim()
      .min(
        1,
        needsReference(action)
          ? 'payouts.payables.actionDialog.validation.reference'
          : 'payouts.payables.actionDialog.validation.reason',
      )
      .max(needsReference(action) ? 120 : 500),
  })
export type DisbursementActionValues = z.infer<ReturnType<typeof disbursementActionSchema>>

/** One payment of a signed disbursement: at most what is still to pay (minor units). */
export function disbursementPaymentSchema(ctx: { currency: string; remaining: number }) {
  return z
    .object({
      amount: z.string(),
      channel: z.enum(PAYMENT_CHANNELS, { message: 'payouts.payables.payment.validation.channel' }),
      paid_at: z.string().min(1, 'payouts.payables.payment.validation.paidAt'),
      reference: z.string().trim().max(120),
    })
    .superRefine((v, c) => {
      if (!isAmount(v.amount, ctx.currency))
        c.addIssue({
          code: 'custom',
          path: ['amount'],
          message: 'payouts.payables.payment.validation.amount',
        })
      else if (toMinor(v.amount, ctx.currency) > ctx.remaining)
        c.addIssue({
          code: 'custom',
          path: ['amount'],
          message: 'payouts.payables.payment.validation.tooMuch',
        })
    })
}
export type DisbursementPaymentValues = z.infer<ReturnType<typeof disbursementPaymentSchema>>

/** A bill paid outside the app: the day (not in the future), how and the reference. */
export function billPaidSchema(today: string) {
  return z.object({
    paid_at: z
      .string()
      .min(1, 'payouts.payables.billPaid.validation.paidAt')
      .refine((day) => day <= today, 'payouts.payables.billPaid.validation.future'),
    channel: z.string(),
    channel_detail: z.string().trim().max(100),
    reference: z.string().trim().max(120),
  })
}
export type BillPaidValues = z.infer<ReturnType<typeof billPaidSchema>>

/* ---------------- Approvals and exceptions ---------------- */

/** An item's note (empty clears it): at most 1000 characters, as the backend allows. */
export const exceptionNoteSchema = z.object({
  note: z.string().trim().max(1000, 'payouts.approvals.note.validation.tooLong'),
})
export type ExceptionNoteValues = z.infer<typeof exceptionNoteSchema>

/** Who handles the items: '' = back to the agency queue. */
export const exceptionAssignSchema = z.object({ assignee: z.string() })
export type ExceptionAssignValues = z.infer<typeof exceptionAssignSchema>

/** Rejecting an advance needs a reason of 5 to 500 characters (it is kept with the advance). */
export const advanceRejectSchema = z.object({
  reason: z
    .string()
    .trim()
    .min(5, 'payouts.approvals.advance.validation.reason')
    .max(500, 'payouts.approvals.advance.validation.reasonTooLong'),
})
export type AdvanceRejectValues = z.infer<typeof advanceRejectSchema>

/**
 * Sorting out a statement line: what it was; the owner when it belongs to one;
 * the expense category for a cost; how the owner was paid for a payout.
 */
export const sortOutSchema = z
  .object({
    outcome: z.enum(REVIEW_OUTCOMES, { error: 'payouts.approvals.sortOut.validation.outcome' }),
    owner_id: z.string(),
    category: z.enum(REVIEW_CATEGORIES),
    method: z.enum(REVIEW_PAYOUT_METHODS),
    note: z.string().trim().max(1000, 'payouts.approvals.note.validation.tooLong'),
  })
  .superRefine((v, c) => {
    if (reviewNeedsOwner(v.outcome) && !v.owner_id)
      c.addIssue({
        code: 'custom',
        path: ['owner_id'],
        message: 'payouts.approvals.sortOut.validation.owner',
      })
  })
export type SortOutValues = z.infer<typeof sortOutSchema>

/** The payload for the outcome: only the fields it uses. */
export function toDecideReviewPayload(v: SortOutValues) {
  return {
    outcome: v.outcome,
    owner_id: reviewNeedsOwner(v.outcome) ? v.owner_id : undefined,
    category: reviewIsCost(v.outcome) ? v.category : undefined,
    method: v.outcome === 'owner_payout' ? v.method : undefined,
    note: v.note || undefined,
  }
}
