/**
 * Vendor API service — CRUD + account + expenses for the vendor aggregate.
 *
 * NOTE: Creating a vendor with `vendor_kind: 'contractor'` is rejected by the
 * backend (400). Contractors are managed via the maintenance module and share
 * the UUID namespace.
 */

import { apiClient, on403Return } from './apiClient'
import type {
  Vendor,
  VendorAccount,
  CreateVendorRequest,
  UpdateVendorRequest,
  VendorFilter,
  VendorListResponse,
} from '@/types/vendor'
import type { ExpenseListResponse, Expense, VendorAgingReport } from '@/types/expense'

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

function buildVendorParams(filters: VendorFilter = {}, page = 1, limit = 20): string {
  const params = new URLSearchParams()
  const entries = { ...filters, page, limit } as Record<string, unknown>
  for (const [key, value] of Object.entries(entries)) {
    if (value !== undefined && value !== null && value !== '') {
      params.set(key, String(value))
    }
  }
  return params.toString()
}

function unwrap<T>(response: { data: { data?: T; success?: boolean } & T }): T {
  if (response.data && typeof response.data === 'object' && 'data' in response.data && response.data.data !== undefined) {
    return response.data.data as T
  }
  return response.data as T
}

// ---------------------------------------------------------------------------
// Vendor CRUD
// ---------------------------------------------------------------------------

/** GET /api/v1/vendors */
async function listVendors(
  filters: VendorFilter = {},
  page = 1,
  limit = 20,
): Promise<VendorListResponse> {
  const qs = buildVendorParams(filters, page, limit)
  const response = await apiClient.get(`/vendors?${qs}`)
  const data = unwrap(response)
  const raw = data as Record<string, unknown>
  return {
    vendors: (raw.items ?? raw.vendors ?? raw.data ?? []) as Vendor[],
    total: Number(raw.total ?? 0),
    page: Number(raw.page ?? page),
    limit: Number(raw.page_size ?? raw.limit ?? limit),
    has_more: Boolean(raw.has_next ?? raw.has_more ?? false),
  }
}

/** GET /api/v1/vendors/:id */
async function getVendor(id: string): Promise<Vendor> {
  const response = await apiClient.get(`/vendors/${id}`)
  return unwrap(response)
}

/** POST /api/v1/vendors */
async function createVendor(payload: CreateVendorRequest): Promise<Vendor> {
  const response = await apiClient.post('/vendors', payload)
  return unwrap(response)
}

/** PATCH /api/v1/vendors/:id */
async function updateVendor(id: string, payload: UpdateVendorRequest): Promise<Vendor> {
  const response = await apiClient.patch(`/vendors/${id}`, payload)
  return unwrap(response)
}

// ---------------------------------------------------------------------------
// Vendor account + expenses
// ---------------------------------------------------------------------------

/** GET /api/v1/vendors/:id/account */
async function getVendorAccount(id: string): Promise<VendorAccount> {
  const response = await apiClient.get(`/vendors/${id}/account`)
  return unwrap(response)
}

/** GET /api/v1/vendors/:id/expenses */
async function getVendorExpenses(
  id: string,
  page = 1,
  limit = 20,
): Promise<ExpenseListResponse> {
  const response = await apiClient.get(`/vendors/${id}/expenses`, { params: { page, limit } })
  const data = unwrap(response)
  const raw = data as Record<string, unknown>
  return {
    expenses: (raw.items ?? raw.expenses ?? raw.data ?? []) as Expense[],
    total: Number(raw.total ?? 0),
    page: Number(raw.page ?? page),
    limit: Number(raw.page_size ?? raw.limit ?? limit),
    has_more: Boolean(raw.has_next ?? raw.has_more ?? false),
  }
}

/** GET /api/v1/vendors/payables/aging */
async function getPayablesAging(): Promise<VendorAgingReport> {
  try {
    const response = await apiClient.get('/vendors/payables/aging')
    return unwrap(response)
  } catch (err) {
    const empty = { amount: 0, amount_major: 0, currency: 'XOF' }
    return on403Return(err, 'financial:read', {
      current: empty,
      days_31_60: empty,
      days_61_90: empty,
      days_90_plus: empty,
      total: empty,
      by_vendor: [],
    })
  }
}

// ---------------------------------------------------------------------------
// Public API
// ---------------------------------------------------------------------------

export const vendorApi = {
  listVendors,
  getVendor,
  createVendor,
  updateVendor,
  getVendorAccount,
  getVendorExpenses,
  getPayablesAging,
}
