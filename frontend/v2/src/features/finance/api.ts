import { api, ApiError, type ApiPaginatedData } from '@/lib/api'
import { incurredPeriod } from '@/features/owners/api'
import { EXPENSE_CATEGORIES, type ApiExpense } from '@/features/owners/types'
import {
  AGENCY_PURPOSES,
  FINANCE_BEARER_TYPES,
  FUNDING_SOURCES,
  OWNER_SHARE_PURPOSES,
  RECIPIENT_TYPES,
  isOwnerShare,
  type CreateExpensePayload,
  type ExpenseListFilters,
} from './types'

export const financeKeys = {
  all: ['finance'] as const,
  expenses: () => [...financeKeys.all, 'expenses'] as const,
  expenseList: (filters: ExpenseListFilters) =>
    [...financeKeys.expenses(), 'list', filters] as const,
  expenseFigures: () => [...financeKeys.expenses(), 'figures'] as const,
  leaseName: (id: string) => [...financeKeys.all, 'lease-name', id] as const,
  expense: (id: string) => [...financeKeys.expenses(), 'detail', id] as const,
  vendorOptions: (search: string) => [...financeKeys.all, 'vendor-options', search] as const,
  leaseOptions: (search: string) => [...financeKeys.all, 'lease-options', search] as const,
  propertyOptions: (ownerId: string, search: string) =>
    [...financeKeys.all, 'property-options', ownerId, search] as const,
  units: (propertyId: string) => [...financeKeys.all, 'units', propertyId] as const,
  receipt: (fileId: string) => [...financeKeys.all, 'receipt', fileId] as const,
  /** The names behind an expense's ids. */
  ownerName: (id: string) => [...financeKeys.all, 'owner-name', id] as const,
  propertyName: (id: string) => [...financeKeys.all, 'property-name', id] as const,
}

export const EXPENSE_PAGE_SIZES = [10, 20, 50] as const
export const EXPENSES_PAGE_SIZE = 20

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
 * - owner and passthrough need `bearer_id` (an owner), renter needs the renter
 *   and their `lease_id`; agency has none;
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
  const renter = payload.bearerType === 'renter'
  if ((share || renter) && !payload.bearerId) invalid('bearer_required')
  if (payload.bearerType === 'agency' && payload.bearerId) invalid('bearer_not_allowed')
  if (renter && !payload.leaseId) invalid('lease_required')
  if (renter && payload.purpose !== undefined) invalid('purpose_bearer_mismatch')
  if (
    payload.recipientType !== undefined &&
    !(RECIPIENT_TYPES as readonly string[]).includes(payload.recipientType)
  ) {
    invalid('invalid_recipient_type')
  }
  for (const id of [
    payload.bearerId,
    payload.propertyId,
    payload.unitId,
    payload.leaseId,
    payload.vendorId,
  ]) {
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
    unit_id: payload.unitId,
    lease_id: payload.leaseId,
    vendor_id: payload.vendorId,
    channel: payload.channel || undefined,
    channel_detail: payload.channelDetail?.trim() || undefined,
    payment_reference: payload.paymentReference?.trim() || undefined,
    recipient_type: payload.recipientType,
    recipient_name: payload.recipientType ? payload.recipientName?.trim() || undefined : undefined,
    incurred_date: payload.incurredDate,
    due_date: payload.dueDate,
    purpose: payload.purpose,
    funded_by: payload.fundedBy,
  })
}

/**
 * GET /expenses for the whole agency (needs financial:read). The server does
 * the filtering; an empty filter is left out. The query names are the ones the
 * owner Expenses tab sends (`limit`, `incurred_from`, `incurred_to`, `search`).
 */
export async function listExpenses(filters: ExpenseListFilters, signal?: AbortSignal) {
  const data = await api.get<ApiPaginatedData<ApiExpense>>('/expenses', {
    query: {
      page: filters.page,
      limit: filters.pageSize,
      status: filters.status,
      category: filters.category,
      bearer_type: filters.bearerType,
      ...incurredPeriod(filters.incurredFrom, filters.incurredTo),
      search: filters.search,
    },
    signal,
  })
  const total = data.total ?? 0
  return {
    items: data.items ?? [],
    total,
    totalPages: Math.max(1, data.total_pages || Math.ceil(total / filters.pageSize)),
  }
}

/** GET /vendors?status=active&search=: the first ten matches, for the vendor picker. */
export async function searchVendors(search: string, signal?: AbortSignal) {
  const data = await api.get<ApiPaginatedData<{ id: string; display_name: string }>>('/vendors', {
    query: { status: 'active', search: search || undefined, page: 1, limit: 10 },
    signal,
  })
  return data.items ?? []
}
