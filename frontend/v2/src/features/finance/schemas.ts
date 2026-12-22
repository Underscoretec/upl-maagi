import { z } from 'zod'

import { FALLBACK_CURRENCY } from '@/features/agency/useAgencyCurrency'

import { EXPENSE_CATEGORIES } from '@/features/owners/types'
import {
  AGENCY_PURPOSES,
  FINANCE_BEARER_TYPES,
  FUNDING_SOURCES,
  OWNER_SHARE_PURPOSES,
  isOwnerShare,
} from './types'

// Messages are i18n keys; FormMessage translates them.

/** The form's "let the backend choose" for purpose and funding (a Select cannot hold ''). */
export const AUTO = 'auto'

const text = (max: number) => z.string().trim().max(max, { error: 'finance.validation.tooLong' })
const money = z.string().trim()
const isMoney = (v: string) => /^\d+([.,]\d{1,2})?$/.test(v) && Number(v.replace(',', '.')) > 0

const isRealDay = (value: string) => {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(value)) return false
  const d = new Date(`${value}T00:00:00Z`)
  return !Number.isNaN(d.getTime()) && d.toISOString().slice(0, 10) === value
}
/** Today in local time + 1 day: the backend refuses an incurred date more than a day ahead. */
const latestIncurred = () => {
  const d = new Date()
  d.setDate(d.getDate() + 1)
  return new Date(d.getTime() - d.getTimezoneOffset() * 60_000).toISOString().slice(0, 10)
}

export const createExpenseSchema = z
  .object({
    bearer_type: z.enum(FINANCE_BEARER_TYPES),
    owner_id: z.string(),
    property_id: z.string(),
    category: z.enum(EXPENSE_CATEGORIES, { error: 'finance.validation.categoryRequired' }),
    subcategory: text(100),
    description: z
      .string()
      .trim()
      .min(1, { error: 'finance.validation.descriptionRequired' })
      .max(2000, { error: 'finance.validation.tooLong' }),
    reference: text(100),
    amount: money.refine(isMoney, { error: 'finance.validation.amountInvalid' }),
    tax_amount: money.refine((v) => !v || isMoney(v), { error: 'finance.validation.taxInvalid' }),
    currency: z
      .string()
      .trim()
      .regex(/^[A-Za-z]{3}$/, { error: 'finance.validation.currencyInvalid' }),
    incurred_date: z
      .string()
      .trim()
      .refine(isRealDay, { error: 'finance.validation.dateInvalid' })
      .refine((v) => !isRealDay(v) || v <= latestIncurred(), {
        error: 'finance.validation.dateFuture',
      }),
    due_date: z
      .string()
      .trim()
      .refine((v) => !v || isRealDay(v), { error: 'finance.validation.dateInvalid' }),
    purpose: z.string(),
    funded_by: z.string(),
  })
  .refine((v) => !isOwnerShare(v.bearer_type) || !!v.owner_id, {
    path: ['owner_id'],
    error: 'finance.validation.ownerRequired',
  })
  .refine(
    (v) => {
      const allowed: readonly string[] = isOwnerShare(v.bearer_type)
        ? OWNER_SHARE_PURPOSES
        : AGENCY_PURPOSES
      return v.purpose === AUTO || allowed.includes(v.purpose)
    },
    { path: ['purpose'], error: 'finance.validation.purposeMismatch' },
  )
  .refine(
    (v) =>
      v.funded_by === AUTO ||
      (isOwnerShare(v.bearer_type) && (FUNDING_SOURCES as readonly string[]).includes(v.funded_by)),
    { path: ['funded_by'], error: 'finance.validation.fundingMismatch' },
  )
  .refine((v) => !v.due_date || !isRealDay(v.incurred_date) || v.due_date >= v.incurred_date, {
    path: ['due_date'],
    error: 'finance.validation.dueBeforeIncurred',
  })

export type CreateExpenseInput = z.input<typeof createExpenseSchema>
export type CreateExpenseValues = z.output<typeof createExpenseSchema>

export const emptyCreateExpense = (currency = FALLBACK_CURRENCY): CreateExpenseInput => ({
  bearer_type: 'owner',
  owner_id: '',
  property_id: '',
  category: 'maintenance',
  subcategory: '',
  description: '',
  reference: '',
  amount: '',
  tax_amount: '',
  currency,
  incurred_date: new Date(Date.now() - new Date().getTimezoneOffset() * 60_000)
    .toISOString()
    .slice(0, 10),
  due_date: '',
  purpose: AUTO,
  funded_by: AUTO,
})
