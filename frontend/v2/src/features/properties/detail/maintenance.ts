import { FALLBACK_CURRENCY } from '@/features/agency/useAgencyCurrency'
import type { Money } from '@/lib/format'
import type { ApiExpense } from './api'

/** Expense categories the Maintenance figure adds up. */
const MAINTENANCE_CATEGORIES = new Set(['maintenance', 'repair'])
/** Expenses that were never spent. */
const NOT_SPENT = new Set(['voided', 'rejected'])

/**
 * The property's maintenance and repair spending, in the currency of the
 * first such expense (others are left out: amounts in different currencies
 * cannot be added). Zero when there is none: null currency → the fallback given (the agency's).
 */
export function maintenanceTotal(
  expenses: readonly ApiExpense[],
  fallbackCurrency = FALLBACK_CURRENCY,
): Money {
  let currency: string | null = null
  let amount = 0
  for (const expense of expenses) {
    if (!MAINTENANCE_CATEGORIES.has(expense.category) || NOT_SPENT.has(expense.status)) continue
    currency ??= expense.total_amount.currency
    if (expense.total_amount.currency === currency) amount += expense.total_amount.amount
  }
  return { amount, currency: currency ?? fallbackCurrency }
}
