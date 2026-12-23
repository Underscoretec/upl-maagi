import { api, isApiError, toPaginated, type ApiPaginatedData } from '@/lib/api'
import type {
  ApiCommissionRule,
  ApiFinancialDefaults,
  ApiFirstInvoicePreview,
  ApiLease,
  ApiLeaseListItem,
  ApiLeasePaymentRow,
  ApiLeasePaymentSummary,
  ApiLeaseStats,
  ApiRenterPage,
  ApiWithholdingRule,
  CreateLeasePayload,
  FirstInvoicePreviewInput,
  LeaseListFilters,
  PartyRole,
} from './types'

/**
 * The lease endpoints (rental/presentation/handlers/lease_handler*.go).
 * GET /leases and /leases/stats check no permission (backend request #4):
 * every agency user may read them.
 */

/** Rows per page. The backend's default is 20, its maximum 100. */
export const LEASES_PAGE_SIZE = 20

/** "Ending soon": the window GET /leases/stats uses for expiring_soon. */
export const EXPIRING_WITHIN_DAYS = 60

export const leaseKeys = {
  all: ['leases'] as const,
  lists: () => [...leaseKeys.all, 'list'] as const,
  list: (filters: LeaseListFilters) => [...leaseKeys.lists(), filters] as const,
  stats: () => [...leaseKeys.all, 'stats'] as const,
  detail: (id: string) => [...leaseKeys.all, 'detail', id] as const,
  paymentSummary: (id: string) => [...leaseKeys.detail(id), 'payment-summary'] as const,
  /** With the language: the rows carry period labels the server writes in it. */
  payments: (id: string, locale: string) => [...leaseKeys.detail(id), 'payments', locale] as const,
  /** With the language: the lines carry descriptions the server writes in it. */
  firstInvoice: (input: FirstInvoicePreviewInput, locale: string) =>
    [...leaseKeys.all, 'first-invoice', input, locale] as const,
  renterOptions: (search: string) => ['renters', 'options', search] as const,
  financialDefaults: () => ['settings', 'financial', 'effective'] as const,
  custodyDefault: () => ['settings', 'config', 'effective', 'deposit-custody'] as const,
  commission: (chain: CommissionChain) => ['commission-rules', 'effective', chain] as const,
  withholdingRule: (year: string) => [...leaseKeys.all, 'withholding-rule', year] as const,
}

/**
 * GET /leases → the standard page. Query: page, page_size, status (one value;
 * not "cancelled", which answers 400 INVALID_QUERY), q (lease number, property
 * name or code, renter name or email), expiring_in_days, sort=field:asc|desc.
 */
export async function listLeases(filters: LeaseListFilters, signal?: AbortSignal) {
  const data = await api.get<ApiPaginatedData<ApiLeaseListItem>>('/leases', {
    query: {
      page: filters.page,
      page_size: LEASES_PAGE_SIZE,
      status: filters.status,
      q: filters.search,
      expiring_in_days: filters.expiring ? EXPIRING_WITHIN_DAYS : undefined,
      sort: filters.sort ? `${filters.sort.field}:${filters.sort.direction}` : undefined,
    },
    signal,
  })
  return toPaginated(data)
}

export function getLeaseStats(signal?: AbortSignal) {
  return api.get<ApiLeaseStats>('/leases/stats', { signal })
}

/** GET /leases/:id → { lease }. 404 for an unknown lease, 400 for an id that is not a UUID. */
export async function getLease(id: string, signal?: AbortSignal) {
  const data = await api.get<{ lease: ApiLease }>(`/leases/${encodeURIComponent(id)}`, { signal })
  return data.lease
}

/** GET /leases/:id/payment-summary: billed and collected from the lease's start to today. */
export function getLeasePaymentSummary(id: string, signal?: AbortSignal) {
  return api.get<ApiLeasePaymentSummary>(`/leases/${encodeURIComponent(id)}/payment-summary`, {
    signal,
  })
}

/**
 * GET /leases/:id/payments → { payments, total }: every invoice of the lease
 * with what was paid on it, and payments recorded without an invoice. Not paged.
 */
export async function listLeasePayments(id: string, signal?: AbortSignal) {
  const data = await api.get<{ payments: ApiLeasePaymentRow[] | null }>(
    `/leases/${encodeURIComponent(id)}/payments`,
    { signal },
  )
  return data.payments ?? []
}

/** Renters the New Lease picker lists per search. */
export const RENTER_OPTIONS_PAGE_SIZE = 20

/**
 * GET /renters?status=active: only an active renter can sign a new lease
 * (lease_crud.go CreateLease). q searches name, company, email, phone and code.
 */
export async function listActiveRenters(search: string, signal?: AbortSignal) {
  const data = await api.get<ApiRenterPage>('/renters', {
    query: {
      status: 'active',
      q: search || undefined,
      page: 1,
      page_size: RENTER_OPTIONS_PAGE_SIZE,
    },
    signal,
  })
  return { items: data.renter_profiles ?? [], total: data.total ?? 0 }
}

/** "code:value,code:value" for the preview's fee_qty and fee_amount. */
const codeList = (map?: Record<string, number>) => {
  const entries = Object.entries(map ?? {})
  return entries.length > 0
    ? entries.map(([code, value]) => `${code}:${value}`).join(',')
    : undefined
}

/**
 * GET /settings/config/first-invoice: the first invoice the agency's rules give
 * for an unsaved lease (needs financial:read or leases:create). Without a rent
 * it answers the rules only (no lines): the default deposit and prepaid months.
 */
export function previewFirstInvoice(input: FirstInvoicePreviewInput, signal?: AbortSignal) {
  return api.get<ApiFirstInvoicePreview>('/settings/config/first-invoice', {
    query: {
      rent: input.rent && input.rent > 0 ? input.rent : undefined,
      currency: input.currency,
      lease_type: input.leaseType,
      term_months: input.termMonths,
      deposit_months: input.depositMonths,
      prepaid_rent_months: input.prepaidMonths,
      fee_qty: codeList(input.feeQuantities),
      fee_amount: codeList(input.feeAmounts),
      custom_lines:
        input.customLines && input.customLines.length > 0
          ? JSON.stringify(input.customLines)
          : undefined,
    },
    signal,
  })
}

/** POST /leases → 201 { lease }: a draft lease. */
export async function createLease(payload: CreateLeasePayload) {
  const data = await api.post<{ lease: ApiLease }>('/leases', payload)
  return data.lease
}

/**
 * Failures of POST /leases that have a sentence. Some come as a code, some
 * only as the message (backend request #18 asks codes for them all).
 */
const CREATE_ERRORS: Record<string, string> = {
  no_rental_engagement: 'noEngagement',
  lease_engagement_state_mismatch: 'engagementNotActive',
  INVALID_FIRST_PAYMENT_INPUTS: 'firstPaymentInputs',
}

/** The i18n key of a failed lease creation. Never the backend's own text. */
export function createLeaseErrorKey(error: unknown): string {
  if (!isApiError(error)) return 'leases.form.errors.generic'
  const known = CREATE_ERRORS[error.code] ?? CREATE_ERRORS[error.message]
  if (known) return `leases.form.errors.${known}`
  if (error.status === 409) return 'leases.form.errors.unitTaken'
  if (error.status === 403) return 'leases.form.errors.forbidden'
  if (error.code === 'network_error') return 'leases.form.errors.network'
  return 'leases.form.errors.generic'
}

/**
 * GET /settings/financial/effective: the agency's payment terms (frequency,
 * basis, due day, grace days) and first payment (deposit and advance months),
 * each resolved over the country's and the platform's.
 */
export function getFinancialDefaults(signal?: AbortSignal) {
  return api.get<ApiFinancialDefaults>('/settings/financial/effective', { signal })
}

/** The config knob that says who holds a new lease's deposit (config registry). */
export const DEPOSIT_CUSTODY_KNOB = 'leasing.deposit_custody_default'

/**
 * GET /settings/config/effective → who holds a new lease's deposit by
 * default: the agency's setting, else the country's. null when not set.
 */
export async function getDepositCustodyDefault(signal?: AbortSignal) {
  const data = await api.get<{ knobs?: { key: string; value: unknown }[] }>(
    '/settings/config/effective',
    { signal },
  )
  const value = data.knobs?.find((knob) => knob.key === DEPOSIT_CUSTODY_KNOB)?.value
  return value === 'held_by_agency' || value === 'held_by_owner' ? value : null
}

/** Where a commission rule is looked for: the unit, then the property, then the engagement. */
export interface CommissionChain {
  propertyId: string
  unitId?: string
  engagementId?: string
}

/**
 * GET /commission-rules/effective?kind=management: the agency commission
 * rule that applies to a unit's rent (lease, unit, property, engagement…).
 * null when none is authored (the answer then has no data).
 */
export async function getEffectiveCommission(chain: CommissionChain, signal?: AbortSignal) {
  const data = await api.get<ApiCommissionRule | null | undefined>('/commission-rules/effective', {
    query: {
      property_id: chain.propertyId,
      unit_id: chain.unitId || undefined,
      engagement_id: chain.engagementId || undefined,
      kind: 'management',
    },
    signal,
  })
  return data && typeof data === 'object' && 'calc_type' in data ? data : null
}

/**
 * GET /leases/withholding-rule?date=: the country's rule for the renter
 * withholding the owner's tax from the rent, for the year of `date`. null
 * when the country has none.
 */
export async function getWithholdingRule(date: string | undefined, signal?: AbortSignal) {
  const data = await api.get<{ available: boolean; rule?: ApiWithholdingRule }>(
    '/leases/withholding-rule',
    { query: { date: date || undefined }, signal },
  )
  return data.available && data.rule ? data.rule : null
}

/** POST /leases/:id/parties: another renter on the lease (co-renter, guarantor…). */
export function addLeaseParty(leaseId: string, party: { renter_id: string; role: PartyRole }) {
  return api.post<unknown>(`/leases/${leaseId}/parties`, party)
}
