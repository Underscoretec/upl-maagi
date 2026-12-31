import type { ApiProspect } from '@/features/prospects/types'
import { api, isApiError, toPaginated, type ApiPaginatedData } from '@/lib/api'
import type {
  ApiCommissionRule,
  ApiFinancialDefaults,
  ApiFirstInvoicePreview,
  ApiLease,
  ApiLeaseAmendment,
  ApiLeaseParty,
  CommissionRulePayload,
  ApiLeaseTransfer,
  NewRenterPayload,
  ApiRenterOption,
  CreateTransferPayload,
  CreateAmendmentPayload,
  ApiLeaseListItem,
  ApiLeasePaymentRow,
  ApiLeasePaymentSummary,
  ApiLeaseStats,
  ApiRenterPage,
  ApiWithholdingRule,
  CreateLeasePayload,
  FirstInvoicePreviewInput,
  LeaseChanges,
  LeaseListFilters,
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
  amendments: (id: string) => [...leaseKeys.detail(id), 'amendments'] as const,
  transfers: (id: string) => [...leaseKeys.detail(id), 'transfers'] as const,
  occupancy: () => [...leaseKeys.all, 'occupancy'] as const,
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

/**
 * PATCH /payments/invoice-settlement/:paymentId, for a cheque or transfer still
 * clearing (needs financial:update). `clear` settles the invoice; `reverse`
 * cancels a payment that will not clear.
 */
export function settlePendingPayment(
  paymentId: string,
  body:
    { action: 'clear'; reference?: string; notes?: string } | { action: 'reverse'; reason: string },
) {
  return api.patch(`/payments/invoice-settlement/${encodeURIComponent(paymentId)}`, body)
}

/** PATCH /leases/:id without an action: only the fields sent change. */
export function updateLease(id: string, changes: LeaseChanges) {
  return api.patch(`/leases/${encodeURIComponent(id)}`, changes)
}

const amendmentsPath = (leaseId: string) => `/leases/${encodeURIComponent(leaseId)}/amendments`

export async function listAmendments(leaseId: string, signal?: AbortSignal) {
  const data = await api.get<ApiLeaseAmendment[] | null>(amendmentsPath(leaseId), { signal })
  return data ?? []
}

export function createAmendment(leaseId: string, body: CreateAmendmentPayload) {
  return api.post<ApiLeaseAmendment>(amendmentsPath(leaseId), body)
}

/** Applies the change to the lease at once, whatever its effective date. */
export function approveAmendment(leaseId: string, amendmentId: string) {
  return api.post(`${amendmentsPath(leaseId)}/${encodeURIComponent(amendmentId)}/approve`, {})
}

export function rejectAmendment(leaseId: string, amendmentId: string, reason: string) {
  return api.post(`${amendmentsPath(leaseId)}/${encodeURIComponent(amendmentId)}/reject`, {
    reason,
  })
}

/**
 * GET /leases/withholding-rule → whether renters may withhold tax from the
 * rent in the agency's country on that day.
 */
export function getWithholdingRule(date: string, signal?: AbortSignal) {
  return api.get<{ available: boolean; rule?: ApiWithholdingRule | null }>(
    '/leases/withholding-rule',
    { query: { date }, signal },
  )
}

export type BulkLeaseAction =
  | { status: 'active' }
  | { status: 'cancelled'; reason: string }
  | { status: 'terminated'; reason: string; termination_date: string; notice_days: number }

/**
 * POST /leases/bulk/status: each lease goes through its normal rules. 200 all
 * done, 207 some (both answer results), 400 LEASE_BULK_ALL_FAILED none.
 */
export function bulkLeaseStatus(leaseIds: string[], action: BulkLeaseAction) {
  return api.post<{ results: { lease_id: string; success: boolean }[] }>('/leases/bulk/status', {
    lease_ids: leaseIds,
    ...action,
  })
}

/** Turns auto-renewal off; only an active lease that renews by itself accepts it. */
export function optOutRenewal(leaseId: string, reason: string) {
  return api.post(`/leases/${encodeURIComponent(leaseId)}/opt-out-renewal`, { reason })
}

/**
 * GET /reporting/kpi-dashboard → unit_stats (kpi_tracker_service.go): the share
 * of the agency's units that are rented, as a percent. Null when it has no unit.
 */
export async function getOccupancyRate(signal?: AbortSignal) {
  const data = await api.get<{ unit_stats?: { total_units?: number; occupancy_rate?: number } }>(
    '/reporting/kpi-dashboard',
    { signal },
  )
  const stats = data.unit_stats
  return stats?.total_units && typeof stats.occupancy_rate === 'number'
    ? stats.occupancy_rate
    : null
}

/**
 * POST /renters → { renter }: an active renter, for a lease about to be made.
 * Deprecated, used because new_renter on POST /leases fails (release.ts).
 */
export async function createLeaseRenter(payload: NewRenterPayload) {
  const data = await api.post<{ renter: { id: string } }>('/renters', payload)
  return data.renter.id
}

export function createRenterErrorKey(error: unknown): string {
  if (!isApiError(error)) return 'leases.form.errors.renterCreate'
  if (error.status === 403) return 'leases.form.errors.renterForbidden'
  if (error.code === 'network_error') return 'leases.form.errors.network'
  // 409: the email or phone is already a renter's. 400: the details were refused.
  if (error.status === 409) return 'leases.form.errors.renterDuplicate'
  if (error.code === 'invalid_tax_number') return 'leases.form.errors.renterTaxNumber'
  if (error.code === 'invalid_postal_address') return 'leases.form.errors.renterAddress'
  if (error.status === 400 || error.status === 422) return 'leases.form.errors.renterInvalid'
  return 'leases.form.errors.renterCreate'
}

/** Prospects ready to become renters (the first 100, as the old app lists them). */
export async function listApprovedProspects(signal?: AbortSignal) {
  const data = await api.get<{ prospects?: ApiProspect[] | null }>('/prospects', {
    query: { status: 'approved', page: 1, limit: 100 },
    signal,
  })
  return data.prospects ?? []
}

const transfersPath = (leaseId: string) => `/leases/${encodeURIComponent(leaseId)}/transfers`

export async function listTransfers(leaseId: string, signal?: AbortSignal) {
  const data = await api.get<ApiLeaseTransfer[] | null>(transfersPath(leaseId), { signal })
  return data ?? []
}

export function createTransfer(leaseId: string, body: CreateTransferPayload) {
  return api.post<ApiLeaseTransfer>(transfersPath(leaseId), body)
}

/** approve applies the new renter (and rent) to the lease at once. */
export function actOnTransfer(
  leaseId: string,
  transferId: string,
  action: 'approve' | 'reject' | 'cancel',
  reason?: string,
) {
  return api.post(
    `${transfersPath(leaseId)}/${encodeURIComponent(transferId)}/${action}`,
    reason ? { reason } : {},
  )
}

/** GET /renters/:id → { renter }: for showing a name. */
export async function getRenter(id: string, signal?: AbortSignal) {
  const data = await api.get<{ renter: ApiRenterOption }>(`/renters/${encodeURIComponent(id)}`, {
    signal,
  })
  return data.renter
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
      composition_choice: input.compositionChoice,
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

/** POST /files, filed under the lease: the signed contract joins the lease's documents. */
export async function uploadSignedContract(leaseId: string, file: File) {
  const form = new FormData()
  form.append('file', file)
  form.append('entity_type', 'lease')
  form.append('entity_id', leaseId)
  const data = await api.post<{ file: { id: string } }>('/files', form)
  return data.file.id
}

/**
 * PATCH /leases/:id {action: "sign"}. The contract is recorded by its API
 * address, which needs a signed-in user and never expires (a storage URL does).
 */
export function signLease(id: string, contractFileId: string) {
  return api.patch(`/leases/${encodeURIComponent(id)}`, {
    action: 'sign',
    signed_contract_url: `/api/v1/files/${encodeURIComponent(contractFileId)}/download`,
  })
}

/** PATCH /leases/:id {action: "activate"}: 409 while the first payment is not collected. */
export function activateLease(id: string) {
  return api.patch(`/leases/${encodeURIComponent(id)}`, { action: 'activate' })
}

/**
 * Failures of POST /leases that have a sentence. Some come as a code, some
 * only as the message (backend request #18 asks codes for them all).
 */
const CREATE_ERRORS: Record<string, string> = {
  no_rental_engagement: 'noEngagement',
  lease_engagement_state_mismatch: 'engagementNotActive',
  lease_engagement_property_mismatch: 'engagementMismatch',
  INVALID_FIRST_PAYMENT_INPUTS: 'firstPaymentInputs',
}

/**
 * The field a refusal is about. Most come only as the server's sentence, which
 * is matched here and never shown.
 */
const FIELD_REFUSALS = [
  [/late fee/i, 'late_fee_amount'],
  [/payment day/i, 'due_day'],
  [/grace period/i, 'grace_days'],
  [/termination notice/i, 'notice_days'],
  [/overlaps with the requested period|unit not found|unit does not belong/i, 'unit_id'],
  [/cannot be assigned to new leases|renter profile/i, 'renter_id'],
  [/end.date must be after/i, 'end_date'],
  [/monthly rent must be/i, 'monthly_rent'],
  [/security deposit cannot/i, 'deposit_months'],
] as const

export type RefusedField = (typeof FIELD_REFUSALS)[number][1]

export function createLeaseRefusedField(error: unknown): RefusedField | null {
  if (!isApiError(error)) return null
  const text = `${error.message} ${typeof error.details === 'string' ? error.details : ''}`
  return FIELD_REFUSALS.find(([pattern]) => pattern.test(text))?.[1] ?? null
}

/** The i18n key of a failed lease creation. Never the backend's own text. */
export function createLeaseErrorKey(error: unknown): string {
  if (!isApiError(error)) return 'leases.form.errors.generic'
  const known = CREATE_ERRORS[error.code] ?? CREATE_ERRORS[error.message]
  if (known) return `leases.form.errors.${known}`
  if (error.status === 409) return 'leases.form.errors.unitTaken'
  if (error.code === 'rental.lease.withholding_needs_tax_number')
    return 'leases.form.errors.withholdingNeedsTaxNumber'
  if (error.code.startsWith('rental.lease.withholding')) return 'leases.form.errors.withholding'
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

/** PATCH /leases/:id: a `from` of null ends the withholding altogether. */
export function setRentWithholding(id: string, value: { from: string; to?: string } | null) {
  return api.patch(`/leases/${encodeURIComponent(id)}`, {
    rent_withholding: value ?? { from: null },
  })
}

/** The lease's own management rates, ended ones included. */
export async function listLeaseCommissions(leaseId: string, signal?: AbortSignal) {
  const data = await api.get<ApiCommissionRule[] | null>('/commission-rules', {
    query: { scope: 'lease', scope_id: leaseId, kind: 'management', include_expired: true },
    signal,
  })
  return data ?? []
}

/**
 * GET /commission-rules/effective?kind=management: the agency commission
 * rule that applies, looked for on the lease, the unit, the property, the
 * engagement, then the agency. Takes a lease (its detail page) or, before the
 * lease exists, the unit/property/engagement chain (New Lease). null when
 * none is authored (the answer then has no data).
 */
export async function getEffectiveCommission(
  target: CommissionChain | ApiLease,
  signal?: AbortSignal,
) {
  const chain: CommissionChain & { leaseId?: string } =
    'id' in target
      ? {
          leaseId: target.id,
          propertyId: target.property_id,
          unitId: target.unit_id ?? undefined,
          engagementId: target.engagement_id ?? undefined,
        }
      : target
  const data = await api.get<ApiCommissionRule | null | undefined>('/commission-rules/effective', {
    query: {
      lease_id: chain.leaseId || undefined,
      property_id: chain.propertyId,
      unit_id: chain.unitId || undefined,
      engagement_id: chain.engagementId || undefined,
      kind: 'management',
    },
    signal,
  })
  return data && typeof data === 'object' && 'calc_type' in data ? data : null
}

/** The server ends the earlier period just before the new one starts. */
export function createCommissionRule(body: CommissionRulePayload) {
  return api.post<ApiCommissionRule>('/commission-rules', body)
}

export function deleteCommissionRule(id: string) {
  return api.delete(`/commission-rules/${encodeURIComponent(id)}`)
}

const partiesPath = (leaseId: string) => `/leases/${encodeURIComponent(leaseId)}/parties`

export async function listLeaseParties(leaseId: string, signal?: AbortSignal) {
  const data = await api.get<{ parties: ApiLeaseParty[] | null }>(partiesPath(leaseId), { signal })
  return data.parties ?? []
}

export function addLeaseParty(
  leaseId: string,
  body: { role: string; responsible_share?: number; notes?: string } & (
    | { renter_id: string }
    // A person who is not a renter, as the old app sends them.
    | { full_name: string; phone?: string; email?: string; salutation?: string }
  ),
) {
  return api.post(partiesPath(leaseId), body)
}

const partyPath = (leaseId: string, partyId: string) =>
  `/leases/${encodeURIComponent(leaseId)}/parties/${encodeURIComponent(partyId)}`

/** PATCH takes the role, share and notes only; a field left out is kept. */
export function updateLeaseParty(
  leaseId: string,
  partyId: string,
  body: {
    role: string
    responsible_share?: number
    notes: string
    /** For a party who is not a renter; "" clears. */
    salutation?: string
    full_name?: string
    phone?: string
    email?: string
  },
) {
  return api.patch(partyPath(leaseId, partyId), body)
}

/** A soft delete: the server keeps the history. */
export function removeLeaseParty(leaseId: string, partyId: string) {
  return api.delete(partyPath(leaseId, partyId))
}

/**
 * PATCH /leases/:id: cancel (a lease that has not started) or terminate (a
 * running one, from a later day, respecting its notice period).
 */
export function endLease(
  id: string,
  body:
    | { action: 'cancel'; reason: string }
    | { action: 'terminate'; reason: string; termination_date: string; notice_days: number },
) {
  return api.patch(`/leases/${encodeURIComponent(id)}`, body)
}

/**
 * POST /reminders/process: the rent due, overdue and lease ending reminders.
 * It takes no lease: it runs for every active lease of the agency. Each type
 * answers "processed", or a text saying why it failed.
 */
export function processReminders() {
  return api.post<Record<string, string>>('/reminders/process')
}
