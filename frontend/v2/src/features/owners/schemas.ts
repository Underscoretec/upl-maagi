import { z } from 'zod'

import { FALLBACK_CURRENCY } from '@/features/agency/useAgencyCurrency'

import { isEmail } from '@/features/auth/schemas'
import { currencyDigits } from '@/features/properties/create/units'
import { phoneError } from '@/lib/phone'
import {
  ADVANCE_FUNDING_SOURCES,
  ADVANCE_REASON_MIN,
  ADVANCE_RECOUPMENT_MODES,
  EXPENSE_CATEGORIES,
  isPersonOwner,
  needsRepresentative,
  OWNER_STATUSES,
  OWNER_TYPES,
} from './types'

// Messages are i18n keys; FormMessage translates them.

const text = (max: number) => z.string().trim().max(max, { error: 'owners.validation.tooLong' })

/** A phone from PhoneInput: empty, or a valid international number (shared rule, lib/phone). */
const optionalPhone = text(30).superRefine((value, ctx) => {
  const problem = value ? phoneError(value) : null
  if (problem) ctx.addIssue({ code: 'custom', message: problem })
})

/** Always check the type-dependent rules, even when another field is invalid, so every error shows at once. */
const always = { when: () => true }

/**
 * The owner form (new and edit). Mirrors the backend's Owner.Validate (owner/domain/owner.go):
 * - a person (individual, sole proprietor): first and last name;
 * - an organisation (every other category): its name;
 * - joint tenancy and succession: also its representative (manager_name).
 * Plus what the backend should check but does not (see CreateOwnerPayload):
 * a valid email, and phone numbers that look like phone numbers.
 */
export const ownerFormSchema = z
  .object({
    owner_type: z.enum(OWNER_TYPES, { error: 'owners.validation.typeRequired' }),
    /** Only the edit form shows it; new owners always start active. */
    status: z.enum(OWNER_STATUSES),
    first_name: text(100),
    last_name: text(100),
    company_name: text(200),
    manager_name: text(200),
    // No `abort: true` here: an explicitly aborted issue would also skip the
    // name rules below, so the format check skips empty and over-long values itself.
    email: z
      .string()
      .trim()
      .min(1, { error: 'owners.validation.emailRequired' })
      .max(254, { error: 'owners.validation.tooLong' })
      .refine((value) => !value || value.length > 254 || isEmail(value), {
        error: 'owners.validation.emailInvalid',
      }),
    phone: optionalPhone,
    secondary_phone: optionalPhone,
    street: text(200),
    city: text(100),
    postal_code: text(20),
    country: text(100),
    national_id: text(50),
    passport_number: text(50),
    tax_id: text(50),
    send_invitation: z.boolean(),
  })
  .refine((v) => !isPersonOwner(v.owner_type) || !!v.first_name, {
    path: ['first_name'],
    error: 'owners.validation.firstNameRequired',
    ...always,
  })
  .refine((v) => !isPersonOwner(v.owner_type) || !!v.last_name, {
    path: ['last_name'],
    error: 'owners.validation.lastNameRequired',
    ...always,
  })
  .refine((v) => isPersonOwner(v.owner_type) || !!v.company_name, {
    path: ['company_name'],
    error: 'owners.validation.entityNameRequired',
    ...always,
  })
  .refine((v) => !needsRepresentative(v.owner_type) || !!v.manager_name, {
    path: ['manager_name'],
    error: 'owners.validation.representativeRequired',
    ...always,
  })

export type OwnerFormInput = z.input<typeof ownerFormSchema>
export type OwnerFormValues = z.output<typeof ownerFormSchema>

/** An empty form: an individual, no invitation. */
export const EMPTY_OWNER: OwnerFormInput = {
  owner_type: 'individual',
  status: 'active',
  first_name: '',
  last_name: '',
  company_name: '',
  manager_name: '',
  email: '',
  phone: '',
  secondary_phone: '',
  street: '',
  city: '',
  postal_code: '',
  country: '',
  national_id: '',
  passport_number: '',
  tax_id: '',
  send_invitation: false,
}

/* ------------------------------------------------------------------ */
/* Bank account form (owner details page)                              */
/* ------------------------------------------------------------------ */

/** The account types the backend accepts (bank_account_service.go). */
export const BANK_ACCOUNT_TYPES = ['bank', 'mobile_money', 'cash', 'other'] as const

/**
 * POST /owners/{id}/bank-accounts: holder, bank and account number are the
 * backend's required fields. The rest is optional; an empty currency lets the
 * backend choose its default.
 */
/** No control characters in a number: they could only come from a paste. */
const noControl = (value: string) =>
  [...value].every((char) => {
    const code = char.charCodeAt(0)
    return code >= 32 && code !== 127
  })
/** BIC/SWIFT: 8 or 11 characters (bank, country, location, optional branch). */
const SWIFT = /^[A-Za-z]{6}[A-Za-z0-9]{2}([A-Za-z0-9]{3})?$/

const bankAccountFields = {
  account_holder_name: z
    .string()
    .trim()
    .min(1, { error: 'owners.bank.validation.holderRequired' })
    .max(200, { error: 'owners.validation.tooLong' }),
  bank_name: z
    .string()
    .trim()
    .min(1, { error: 'owners.bank.validation.bankRequired' })
    .max(200, { error: 'owners.validation.tooLong' }),
  account_type: z.enum(BANK_ACCOUNT_TYPES),
  iban: z
    .string()
    .trim()
    .max(64, { error: 'owners.validation.tooLong' })
    .refine(noControl, { error: 'owners.bank.validation.numberInvalid' }),
  swift: z
    .string()
    .trim()
    .refine((v) => v === '' || SWIFT.test(v), { error: 'owners.bank.validation.swiftInvalid' }),
  currency: z
    .string()
    .trim()
    .refine((v) => v === '' || /^[A-Za-z]{3}$/.test(v), {
      error: 'owners.bank.validation.currencyInvalid',
    }),
  is_primary: z.boolean(),
}

/**
 * POST /owners/{id}/bank-accounts: holder, bank and account number are the
 * backend's required fields. The rest is optional; an empty currency lets the
 * backend choose its default.
 */
export const bankAccountFormSchema = z.object({
  ...bankAccountFields,
  account_number: z
    .string()
    .trim()
    .min(1, { error: 'owners.bank.validation.numberRequired' })
    .max(64, { error: 'owners.validation.tooLong' })
    .refine(noControl, { error: 'owners.bank.validation.numberInvalid' }),
})

/**
 * PATCH /owners/{id}/bank-accounts/{account_id}: the numbers are only ever
 * shown masked, so a blank number keeps the stored one.
 */
export const bankAccountEditSchema = z.object({
  ...bankAccountFields,
  account_number: z
    .string()
    .trim()
    .max(64, { error: 'owners.validation.tooLong' })
    .refine(noControl, { error: 'owners.bank.validation.numberInvalid' }),
})
export type BankAccountFormInput = z.input<typeof bankAccountFormSchema>
export type BankAccountFormValues = z.output<typeof bankAccountFormSchema>

export const EMPTY_BANK_ACCOUNT: BankAccountFormInput = {
  account_holder_name: '',
  bank_name: '',
  account_number: '',
  account_type: 'bank',
  iban: '',
  swift: '',
  currency: '',
  is_primary: false,
}

/* ------------------------------------------------------------------ */
/* Expense form (owner details page, "Record expense")                 */
/* ------------------------------------------------------------------ */

/** A real YYYY-MM-DD day. */
const isRealDay = (value: string) => {
  const date = new Date(`${value}T00:00:00Z`)
  return /^\d{4}-\d{2}-\d{2}$/.test(value) && date.toISOString().slice(0, 10) === value
}

/**
 * POST /expenses for this owner. The amount is typed in major units (1200.5);
 * the bearer is set by the API call, not by the form.
 */
export const expenseFormSchema = z.object({
  category: z.enum(EXPENSE_CATEGORIES, { error: 'owners.expenses.validation.categoryRequired' }),
  description: z
    .string()
    .trim()
    .min(1, { error: 'owners.expenses.validation.descriptionRequired' })
    .max(2000, { error: 'owners.validation.tooLong' }),
  amount: z
    .string()
    .trim()
    .refine((v) => /^\d+([.,]\d{1,2})?$/.test(v) && Number(v.replace(',', '.')) > 0, {
      error: 'owners.expenses.validation.amountInvalid',
    }),
  currency: z
    .string()
    .trim()
    .regex(/^[A-Za-z]{3}$/, { error: 'owners.bank.validation.currencyInvalid' }),
  incurred_date: z
    .string()
    .trim()
    .refine(isRealDay, { error: 'owners.expenses.validation.dateInvalid' }),
  reference: text(100),
})
export type ExpenseFormInput = z.input<typeof expenseFormSchema>
export type ExpenseFormValues = z.output<typeof expenseFormSchema>

export const emptyExpense = (currency = FALLBACK_CURRENCY): ExpenseFormInput => ({
  category: 'maintenance',
  description: '',
  amount: '',
  currency,
  incurred_date: new Date().toISOString().slice(0, 10),
  reference: '',
})

/* ------------------------------------------------------------------ */
/* Advance form (owner details page, "Record an advance")              */
/* ------------------------------------------------------------------ */

const isMajor = (v: string) => /^\d+([.,]\d{1,2})?$/.test(v) && Number(v.replace(',', '.')) > 0

/**
 * POST /owners/{id}/advances. Amounts are typed in major units. The backend
 * wants a reason, and the recoupment terms of the mode:
 * a rate (1 to 100) for `percentage`, a positive amount for `fixed_amount`.
 */
export const advanceFormSchema = z
  .object({
    /** What the owner asked for: only used to check their funds, never sent. */
    requested: z
      .string()
      .trim()
      .refine(isMajor, { error: 'owners.advances.validation.amountInvalid' }),
    amount: z
      .string()
      .trim()
      .refine(isMajor, { error: 'owners.advances.validation.amountInvalid' }),
    currency: z
      .string()
      .trim()
      .regex(/^[A-Za-z]{3}$/, { error: 'owners.bank.validation.currencyInvalid' }),
    fee: z
      .string()
      .trim()
      .refine((v) => !v || isMajor(v), { error: 'owners.advances.validation.feeInvalid' }),
    reason: z
      .string()
      .trim()
      .min(ADVANCE_REASON_MIN, { error: 'owners.advances.validation.reasonShort' })
      .max(2000, { error: 'owners.validation.tooLong' }),
    notes: text(2000),
    recoupment_mode: z.enum(ADVANCE_RECOUPMENT_MODES),
    recoupment_rate: z.string().trim(),
    recoupment_fixed: z.string().trim(),
    funding_source: z.enum(ADVANCE_FUNDING_SOURCES),
    recovery: z.enum(['next', 'month']),
    recovery_start: z
      .string()
      .trim()
      .refine((v) => !v || /^\d{4}-(0[1-9]|1[0-2])$/.test(v), {
        error: 'owners.advances.validation.monthInvalid',
      }),
    agreement_note: text(1000),
  })
  .refine(
    (v) =>
      v.recoupment_mode !== 'percentage' ||
      (/^\d{1,3}$/.test(v.recoupment_rate) &&
        Number(v.recoupment_rate) >= 1 &&
        Number(v.recoupment_rate) <= 100),
    { path: ['recoupment_rate'], error: 'owners.advances.validation.rateInvalid', ...always },
  )
  .refine((v) => v.recoupment_mode !== 'fixed_amount' || isMajor(v.recoupment_fixed), {
    path: ['recoupment_fixed'],
    error: 'owners.advances.validation.fixedInvalid',
    ...always,
  })
  .refine((v) => v.recovery !== 'month' || !!v.recovery_start, {
    path: ['recovery_start'],
    error: 'owners.advances.validation.monthInvalid',
    ...always,
  })
  // XOF has no cents: "1000,50" would be rounded or refused by the server.
  .superRefine((v, ctx) => {
    if (currencyDigits(v.currency) > 0) return
    const fields = ['requested', 'amount', 'fee'] as const
    const typed =
      v.recoupment_mode === 'fixed_amount' ? [...fields, 'recoupment_fixed' as const] : fields
    for (const field of typed) {
      if (isMajor(v[field]) && /[.,]/.test(v[field])) {
        ctx.addIssue({
          code: 'custom',
          path: [field],
          message: 'owners.advances.validation.noDecimals',
        })
      }
    }
  }, always)
/** The typed amount in major units, or null while it is not one this currency allows. */
export function advanceAmount(value: string, currency: string): number | null {
  const text = value.trim()
  if (!isMajor(text) || (currencyDigits(currency) === 0 && /[.,]/.test(text))) return null
  return Number(text.replace(',', '.'))
}

/** The reason for rejecting or writing off an advance (the API wants 5 characters or more). */
export const advanceReasonSchema = z.object({
  reason: z
    .string()
    .trim()
    .min(5, { error: 'owners.advances.validation.decisionReason' })
    .max(500, { error: 'owners.validation.tooLong' }),
})

export type AdvanceFormInput = z.input<typeof advanceFormSchema>
export type AdvanceFormValues = z.output<typeof advanceFormSchema>

export const emptyAdvance = (currency = FALLBACK_CURRENCY): AdvanceFormInput => ({
  requested: '',
  amount: '',
  currency,
  fee: '',
  reason: '',
  notes: '',
  recoupment_mode: 'full',
  recoupment_rate: '',
  recoupment_fixed: '',
  funding_source: 'agency_funds',
  recovery: 'next',
  recovery_start: '',
  agreement_note: '',
})

/* ------------------------------------------------------------------ */
/* Recovery plan form (owner details page, Disbursements tab)          */
/* ------------------------------------------------------------------ */

/**
 * POST /owner-recovery-plans: the instalments of an agreement with an owner who
 * owes the agency. Each is due on a real day, later than the one before (the
 * backend refuses a date in the past or out of order), for a positive amount
 * typed in major units. The page checks that they add up to at most the debt.
 */
export const recoveryPlanFormSchema = z
  .object({
    agreement_ref: text(100),
    notes: text(1000),
    instalments: z
      .array(
        z.object({
          due_on: z
            .string()
            .trim()
            .refine(isRealDay, { error: 'owners.disbursements.plan.validation.dateInvalid' }),
          amount: z
            .string()
            .trim()
            .refine(isMajor, { error: 'owners.disbursements.plan.validation.amountInvalid' }),
        }),
      )
      .min(1, { error: 'owners.disbursements.plan.validation.instalmentsRequired' })
      .max(60, { error: 'owners.disbursements.plan.validation.instalmentsMax' }),
  })
  .superRefine((value, ctx) => {
    const today = new Date().toISOString().slice(0, 10)
    let previous = ''
    value.instalments.forEach((row, index) => {
      if (!isRealDay(row.due_on)) return
      if (row.due_on < today) {
        ctx.addIssue({
          code: 'custom',
          path: ['instalments', index, 'due_on'],
          message: 'owners.disbursements.plan.validation.datePast',
        })
      } else if (previous && row.due_on <= previous) {
        ctx.addIssue({
          code: 'custom',
          path: ['instalments', index, 'due_on'],
          message: 'owners.disbursements.plan.validation.dateOrder',
        })
      }
      previous = row.due_on
    })
  })
export type RecoveryPlanFormInput = z.input<typeof recoveryPlanFormSchema>
export type RecoveryPlanFormValues = z.output<typeof recoveryPlanFormSchema>

export const emptyRecoveryPlan = (): RecoveryPlanFormInput => ({
  agreement_ref: '',
  notes: '',
  instalments: [{ due_on: '', amount: '' }],
})

/* ------------------------------------------------------------------ */
/* Payout actions, partial payments, recovery plan decisions           */
/* ------------------------------------------------------------------ */

/**
 * The one text a payout transition needs: the bank reference of a deposit or
 * confirmation, or the reason of a cancel or failure. Required for those four;
 * "request signature" needs nothing (the field is then left empty).
 */
export const payoutActionSchema = z.object({
  text: z.string().trim().max(200, { error: 'owners.validation.tooLong' }),
})
export type PayoutActionFormValues = z.output<typeof payoutActionSchema>

/** YYYY-MM-DD of today, in UTC (dates from the API are UTC). */
export const todayIso = () => new Date().toISOString().slice(0, 10)

/**
 * A partial payment of a signed payout. The amount is in MAJOR units (what the
 * API takes) and may not exceed what remains, nor have more decimals than the
 * currency; a payment cannot be dated in the future.
 */
export const payoutPaymentSchema = (remaining: number, digits: number) =>
  z.object({
    amount: z
      .string()
      .trim()
      .min(1, { error: 'owners.payout.validation.amountRequired' })
      .refine((v) => /^\d+([.,]\d+)?$/.test(v), { error: 'owners.payout.validation.amountInvalid' })
      .refine((v) => (v.split(/[.,]/)[1]?.length ?? 0) <= digits, {
        error: 'owners.payout.validation.amountDecimals',
      })
      .refine((v) => Number(v.replace(',', '.')) > 0, {
        error: 'owners.payout.validation.amountInvalid',
      })
      .refine((v) => Number(v.replace(',', '.')) <= remaining, {
        error: 'owners.payout.validation.amountTooHigh',
      }),
    channel: z.enum(['bank_transfer', 'mobile_money', 'cash', 'check', 'other']),
    paid_at: z.string().refine((v) => v === '' || (isRealDay(v) && v <= todayIso()), {
      error: 'owners.payout.validation.dateInvalid',
    }),
    reference: z.string().trim().max(100, { error: 'owners.validation.tooLong' }),
  })
export type PayoutPaymentFormValues = z.output<ReturnType<typeof payoutPaymentSchema>>

/** The optional reason given when rejecting or cancelling a recovery plan. */
export const planActionSchema = z.object({
  reason: z.string().trim().max(500, { error: 'owners.validation.tooLong' }),
})
