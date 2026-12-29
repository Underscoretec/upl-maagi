import type { ApiExpense } from '@/features/owners/types'
import { api, ApiError, type ApiPaginatedData } from '@/lib/api'
import type {
  CreateVendorPayload,
  Vendor,
  VendorAccount,
  VendorBankDetails,
  VendorListFilters,
  VendorListItem,
  VendorPayablesAging,
} from './types'

export const vendorKeys = {
  all: ['vendors'] as const,
  aging: () => [...vendorKeys.all, 'aging'] as const,
  list: (filters: VendorListFilters) => [...vendorKeys.all, 'list', filters] as const,
  detail: (id: string) => [...vendorKeys.all, 'detail', id] as const,
  account: (id: string) => [...vendorKeys.all, 'account', id] as const,
  expenses: (id: string, page: number) => [...vendorKeys.all, 'expenses', id, page] as const,
}

export const VENDOR_PAGE_SIZES = [10, 20, 50] as const
export const VENDORS_PAGE_SIZE = 20

/**
 * GET /vendors: one page, filtered by the server (it cannot sort).
 * The spec names the size `page_size`; the old apps and the pickers send
 * `limit`. Both are sent, and the size the server answers with is used.
 */
export async function listVendors(filters: VendorListFilters, signal?: AbortSignal) {
  const data = await api.get<ApiPaginatedData<VendorListItem>>('/vendors', {
    query: {
      page: filters.page,
      page_size: filters.pageSize,
      limit: filters.pageSize,
      kind: filters.kind,
      status: filters.status,
      search: filters.search,
    },
    signal,
  })
  const items = data.items ?? []
  const total = data.total ?? items.length
  const pageSize = data.page_size || filters.pageSize
  return {
    items,
    total,
    pageSize,
    totalPages: Math.max(1, data.total_pages || Math.ceil(total / pageSize)),
  }
}

/** POST /vendors: the server also opens the vendor's account. */
export function createVendor(payload: CreateVendorPayload) {
  return api.post<VendorListItem>('/vendors', payload)
}

export const VENDOR_EXPENSES_PAGE_SIZE = 10

const SAFE_ID = /^[A-Za-z0-9_-]+$/

/** `/vendors/{id}` + `suffix`; an id that could change the path is never sent. */
function vendorPath(id: string, suffix = '') {
  if (!SAFE_ID.test(id)) throw new ApiError(404, 'not_found', 'Invalid vendor id')
  return `/vendors/${id}${suffix}`
}

/** "••••6789"; a number too short to keep four digits is hidden whole. */
export function maskNumber(value: string | null | undefined) {
  const text = value?.replace(/\s+/g, '') ?? ''
  if (!text) return ''
  return text.length > 4 ? `••••${text.slice(-4)}` : '••••'
}

/** The response holds the numbers in full: they are masked before being cached. */
export async function getVendor(id: string, signal?: AbortSignal): Promise<Vendor> {
  const vendor = await api.get<Vendor>(vendorPath(id), { signal })
  const bank: VendorBankDetails | null | undefined = vendor.bank_details
  return {
    ...vendor,
    bank_details: bank && {
      ...bank,
      account_number: maskNumber(bank.account_number),
      iban: maskNumber(bank.iban),
      routing_code: maskNumber(bank.routing_code),
    },
  }
}

export function getVendorAccount(id: string, signal?: AbortSignal) {
  return api.get<VendorAccount>(vendorPath(id, '/account'), { signal })
}

export async function listVendorExpenses(id: string, page: number, signal?: AbortSignal) {
  const size = VENDOR_EXPENSES_PAGE_SIZE
  const data = await api.get<ApiPaginatedData<ApiExpense>>(vendorPath(id, '/expenses'), {
    query: { page, page_size: size, limit: size },
    signal,
  })
  const items = data.items ?? []
  const total = data.total ?? items.length
  const pageSize = data.page_size || size
  return {
    items,
    total,
    pageSize,
    totalPages: Math.max(1, data.total_pages || Math.ceil(total / pageSize)),
  }
}

/** `/payment-destinations/{id}`, after checking the id. */
function accountPath(id: string) {
  if (!SAFE_ID.test(id)) throw new ApiError(404, 'not_found', 'Invalid account id')
  return `/payment-destinations/${id}`
}

/** PATCH /payment-destinations/{id}: the server demotes the previous primary. */
export function makePrimaryAccount(id: string) {
  return api.patch<unknown>(accountPath(id), { is_primary: true })
}

/** DELETE /payment-destinations/{id}: a soft delete; past payments keep their copy. */
export function removeAccount(id: string) {
  return api.delete<void>(accountPath(id))
}

/** An answer without the figures is an error, never "nothing owed". */
export async function getPayablesAging(signal?: AbortSignal) {
  const data = await api.get<VendorPayablesAging>('/vendors/payables/aging', { signal })
  const figures = [
    data?.current,
    data?.days_31_60,
    data?.days_61_90,
    data?.days_90_plus,
    data?.total,
  ]
  if (figures.some((money) => typeof money?.amount !== 'number')) {
    throw new ApiError(502, 'invalid_response', 'Incomplete ageing report')
  }
  return data
}
