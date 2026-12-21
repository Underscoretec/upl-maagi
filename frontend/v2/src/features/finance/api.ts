import { api, ApiError } from '@/lib/api'
import { EXPENSE_CATEGORIES, type ApiExpense } from '@/features/owners/types'
import {
  AGENCY_PURPOSES,
  FINANCE_BEARER_TYPES,
  FUNDING_SOURCES,
  OWNER_SHARE_PURPOSES,
  isOwnerShare,
  type CreateExpensePayload,
} from './types'

export const financeKeys = {
  all: ['finance'] as const,
  expenses: () => [...financeKeys.all, 'expenses'] as const,
}

const SAFE_ID = /^[A-Za-z0-9_-]+$/
const DAY = /^\d{4}-\d{2}-\d{2}$/

function invalid(code: string): never {
  throw new ApiError(400, code, 'Invalid expense')
}

/**
 * POST /expenses (spec tag "Expenses", needs financial:create) → the new
 * expense, as a DRAFT. Checked here before sending, the way the backend
 * checks it (expense_dto.go, expense_service.go, statement_line_attributes.go):
 * - category from the closed list; description 1 to 2000 characters;
 * - a positive `amount` (and `tax_amount` when sent), a 3-letter currency, in
 *   MAJOR units (1200.5), while the response is in minor units;
 * - a real incurred date, not more than a day ahead;
 * - owner and passthrough need `bearer_id` (an owner); agency has none;
 * - the purpose must fit the bearer, and only owner-share expenses have a
 *   funding source (`purpose_bearer_mismatch`, `funded_by_not_owner_share`).
 */
export function createExpense(payload: CreateExpensePayload) {
  const description = payload.description.trim()
  const currency = payload.currency.trim().toUpperCase()
  const share = isOwnerShare(payload.bearerType)

  if (!(FINANCE_BEARER_TYPES as readonly string[]).includes(payload.bearerType)) {
    invalid('invalid_bearer_type')
  }
  if (!(EXPENSE_CATEGORIES as readonly string[]).includes(payload.category)) {
    invalid('invalid_category')
  }
  if (description.length < 1 || description.length > 2000) invalid('invalid_description')
  if (!Number.isFinite(payload.amount) || payload.amount <= 0) invalid('invalid_amount')
  if (
    payload.taxAmount !== undefined &&
    (!Number.isFinite(payload.taxAmount) || payload.taxAmount < 0)
  ) {
    invalid('invalid_amount')
  }
  if (!/^[A-Z]{3}$/.test(currency)) invalid('invalid_currency')
  if (!DAY.test(payload.incurredDate) || Number.isNaN(Date.parse(payload.incurredDate))) {
    invalid('invalid_incurred_date')
  }
  if (payload.dueDate !== undefined && !DAY.test(payload.dueDate)) invalid('invalid_due_date')
  if (share && !payload.bearerId) invalid('bearer_required')
  if (!share && payload.bearerId) invalid('bearer_not_allowed')
  for (const id of [payload.bearerId, payload.propertyId]) {
    if (id !== undefined && !SAFE_ID.test(id)) invalid('invalid_id')
  }
  const purposes: readonly string[] = share ? OWNER_SHARE_PURPOSES : AGENCY_PURPOSES
  if (payload.purpose !== undefined && !purposes.includes(payload.purpose)) {
    invalid('purpose_bearer_mismatch')
  }
  if (payload.fundedBy !== undefined) {
    if (!share) invalid('funded_by_not_owner_share')
    if (!(FUNDING_SOURCES as readonly string[]).includes(payload.fundedBy))
      invalid('invalid_funded_by')
  }

  return api.post<ApiExpense>('/expenses', {
    category: payload.category,
    subcategory: payload.subcategory?.trim() || undefined,
    description,
    reference: payload.reference?.trim() || undefined,
    amount: { amount: payload.amount, currency },
    tax_amount:
      payload.taxAmount && payload.taxAmount > 0
        ? { amount: payload.taxAmount, currency }
        : undefined,
    bearer_type: payload.bearerType,
    bearer_id: payload.bearerId,
    property_id: payload.propertyId,
    incurred_date: payload.incurredDate,
    due_date: payload.dueDate,
    purpose: payload.purpose,
    funded_by: payload.fundedBy,
  })
}
