import { api } from '@/lib/api'
import { isApiError } from '@/lib/api/errors'
import type {
  ArrearsFilters,
  ArrearsPage,
  ArrearsSummary,
  CreatePromisePayload,
  PaymentPromise,
  PromiseAction,
} from './types'

export const arrearsKeys = {
  all: ['arrears'] as const,
  list: (filters: ArrearsFilters) => ['arrears', 'list', filters] as const,
  promises: (renterId: string) => ['arrears', 'promises', renterId] as const,
}

const EMPTY_SUMMARY: ArrearsSummary = {
  total_outstanding: 0,
  currency: '',
  tenants_concerned: 0,
  avg_outstanding: 0,
  avg_days_overdue: 0,
  aging: { d1_7: 0, d8_30: 0, d31_60: 0, d60_plus: 0 },
}

/** One page of renters in arrears for a month, with the month's figures (GET /arrears). */
export async function listArrears(
  filters: ArrearsFilters,
  signal?: AbortSignal,
): Promise<ArrearsPage> {
  const data = await api.get<Partial<ArrearsPage> | null>('/arrears', {
    query: {
      month: filters.month,
      search: filters.search.trim() || undefined,
      page: filters.page,
      page_size: filters.pageSize,
    },
    signal,
  })
  const summary = { ...EMPTY_SUMMARY, ...data?.summary }
  return {
    summary: { ...summary, aging: { ...EMPTY_SUMMARY.aging, ...data?.summary?.aging } },
    cases: data?.cases ?? [],
    total: data?.total ?? 0,
    page: data?.page ?? filters.page,
    page_size: data?.page_size ?? filters.pageSize,
    month: data?.month ?? filters.month,
  }
}

/** A renter's promises, newest first (GET /arrears/promises). */
export async function listPromises(renterId: string, signal?: AbortSignal) {
  const data = await api.get<{ promises?: PaymentPromise[] | null } | null>('/arrears/promises', {
    query: { renter_id: renterId, page_size: 50 },
    signal,
  })
  return data?.promises ?? []
}

/** Record a promise (POST /arrears/promises, collections:manage). */
export function createPromise(payload: CreatePromisePayload) {
  return api.post<PaymentPromise>('/arrears/promises', payload)
}

/** Mark a promise kept or cancel it (PATCH /arrears/promises/:id, collections:manage). */
export function closePromise(id: string, action: PromiseAction) {
  return api.patch<PaymentPromise>(`/arrears/promises/${encodeURIComponent(id)}`, { action })
}

/** The message for a failed call: its code when known, else a generic one. */
export function arrearsErrorKey(
  error: unknown,
  te: (key: string) => boolean,
  fallback = 'arrears.errors.generic',
): string {
  if (isApiError(error)) {
    if (error.status === 403) return 'arrears.errors.forbidden'
    if (error.code === 'network_error') return 'arrears.errors.network'
    const key = `arrears.errors.codes.${error.code}`
    if (error.code && te(key)) return key
  }
  return fallback
}
