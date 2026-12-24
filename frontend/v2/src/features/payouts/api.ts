import { AGENCY_PROFILES, normalizeProfile } from '@/features/auth/workspace'
import type { ApiUserListItem } from '@/features/properties/staff'
import { api, isApiError, toPaginated, type ApiPaginatedData } from '@/lib/api'
import type {
  AgencyFunds,
  ApiBatch,
  ApiDisbursement,
  BatchAction,
  BatchActionResult,
  ApiRenterOption,
  ApiVendor,
  ApiDisbursementRow,
  ApprovedBill,
  CreateBatchPayload,
  CreateDestinationPayload,
  CreateDisbursementPayload,
  DecideReviewPayload,
  DisbursementKpis,
  DisbursementListFilters,
  DisbursementPage,
  ExceptionAction,
  ExceptionList,
  MarkBillPaidPayload,
  OwnerFundsDetail,
  OwnerFundsList,
  PaidBillFilters,
  PaidBillPage,
  PayeeType,
  PaymentDestination,
  TeamMember,
} from './types'

/**
 * Finance → Payouts. The same endpoints as the old app's Payment Center
 * (frontend/maagi-ui: ownerFundsApi, disbursementApi, disbursementBatchesApi,
 * paymentDestinationApi), all in docs/api/paths/financial.yaml.
 */

const SAFE_ID = /^[A-Za-z0-9_-]+$/

export const payoutKeys = {
  all: ['payouts'] as const,
  funds: (asOf: string) => ['payouts', 'funds', asOf] as const,
  ownerFunds: (ownerId: string, asOf: string) => ['payouts', 'owner-funds', ownerId, asOf] as const,
  agencyFunds: () => ['payouts', 'agency-funds'] as const,
  destinations: (payeeType: string, payeeId: string) =>
    ['payouts', 'destinations', payeeType, payeeId] as const,
  approvedBills: () => ['payouts', 'approved-bills'] as const,
  vendors: () => ['payouts', 'vendors'] as const,
  renters: (search: string) => ['payouts', 'renters', search] as const,
  disbursements: () => ['payouts', 'disbursements'] as const,
  disbursementList: (filters: DisbursementListFilters) =>
    ['payouts', 'disbursements', 'list', filters] as const,
  disbursementKpis: (payeeType: string) => ['payouts', 'disbursements', 'kpis', payeeType] as const,
  disbursement: (id: string) => ['payouts', 'disbursements', 'one', id] as const,
  disbursementPayments: (id: string) => ['payouts', 'disbursements', 'payments', id] as const,
  paidBills: (filters: PaidBillFilters) => ['payouts', 'paid-bills', filters] as const,
  batches: () => ['payouts', 'batches'] as const,
  batch: (id: string) => ['payouts', 'batches', 'one', id] as const,
  exceptions: () => ['payouts', 'exceptions'] as const,
  exceptionList: (state: 'open' | 'closed') => ['payouts', 'exceptions', state] as const,
  team: () => ['payouts', 'team'] as const,
}

/**
 * GET /accounts/owners/funds (financial:read): every owner's funds and the
 * agency totals. `asOf` (YYYY-MM-DD, in the past) reads them as they stood
 * that day; empty for today.
 */
export async function listOwnerFunds(asOf = '', signal?: AbortSignal) {
  const data = await api.get<OwnerFundsList>('/accounts/owners/funds', {
    query: { as_of: asOf || undefined },
    signal,
  })
  return { ...data, owners: data.owners ?? [] }
}

/** GET /accounts/owners/funds/{owner_id}: one owner's funds sheet, with the movements behind it. */
export function getOwnerFundsDetail(ownerId: string, asOf = '', signal?: AbortSignal) {
  if (!SAFE_ID.test(ownerId)) throw new Error('invalid owner id')
  return api.get<OwnerFundsDetail>(`/accounts/owners/funds/${ownerId}`, {
    query: { as_of: asOf || undefined },
    signal,
  })
}

/** GET /accounts/agency/funds: the agency's own money available for advances. */
export function getAgencyFunds(signal?: AbortSignal) {
  return api.get<AgencyFunds>('/accounts/agency/funds', { signal })
}

/** POST /disbursements: a draft disbursement, shown in Payables. */
export function createDisbursement(payload: CreateDisbursementPayload) {
  return api.post<ApiDisbursement>('/disbursements', payload)
}

/**
 * POST /payment-batches: drafts one disbursement per owner and requests the
 * agency advances above their available funds. Also used by New Disbursement
 * for one owner paid more than they have (old app: the "one-owner batch").
 */
export function createBatch(payload: CreateBatchPayload) {
  return api.post<ApiBatch>('/payment-batches', payload)
}

/** GET /payment-batches (financial:read): the Payment Center batches, newest first (the server's default 50). */
export async function listBatches(signal?: AbortSignal) {
  const data = await api.get<ApiBatch[] | null>('/payment-batches', { signal })
  return data ?? []
}

/** GET /payment-batches/{id}: one batch with its rows. */
export function getBatch(id: string, signal?: AbortSignal) {
  if (!SAFE_ID.test(id)) throw new Error('invalid batch id')
  return api.get<ApiBatch>(`/payment-batches/${id}`, { signal })
}

/**
 * PATCH /payment-batches/{id} (financial:create): send the batch's drafts for
 * signature, or record its signed payments as sent with the payment reference
 * (each owner's approved advance leaves with them, as one payment). Every row
 * is moved on its own; the answer lists the rows that could not be.
 */
export function runBatchAction(id: string, action: BatchAction) {
  if (!SAFE_ID.test(id)) throw new Error('invalid batch id')
  return api.patch<BatchActionResult>(`/payment-batches/${id}`, action)
}

/** "<kind>:<entity_id>": nothing else is ever sent as a key. */
const EXCEPTION_KEY = /^[a-z_]+:[A-Za-z0-9_-]+$/

/**
 * GET /payment-exceptions (financial:read): the open queue, oldest first, or
 * with `closed` the resolved and dismissed items. The counts always cover the
 * whole open queue.
 */
export async function listExceptions(closed: boolean, signal?: AbortSignal) {
  const data = await api.get<ExceptionList | null>('/payment-exceptions', {
    query: { state: closed ? 'closed' : undefined },
    signal,
  })
  return {
    items: data?.items ?? [],
    counts: data?.counts ?? {},
    group_counts: data?.group_counts ?? {},
    total: data?.total ?? 0,
    action_total: data?.action_total ?? 0,
    owed_total: data?.owed_total ?? 0,
    currency: data?.currency ?? '',
    closed_total: data?.closed_total ?? 0,
  } satisfies ExceptionList
}

/**
 * PATCH /payment-exceptions/{key} (financial:update), 204: assign it (it then
 * shows in that person's My Work) or give it back to the agency queue, set its
 * note, resolve or dismiss it at its current amount (it opens again if the
 * amount changes), or reopen it.
 */
export function runExceptionAction(key: string, action: ExceptionAction) {
  if (!EXCEPTION_KEY.test(key)) throw new Error('invalid exception key')
  return api.patch<unknown>(`/payment-exceptions/${encodeURIComponent(key)}`, action)
}

/**
 * PATCH /financial/review-items/{id} {action: decide} (financial:review_decide):
 * sorts out an imported statement line, for good. An owner or agency expense,
 * an advance or a payout to the owner is recorded, dated as the line; a line
 * settled before go-live or imported twice records nothing. 409
 * review_item_decided when someone already did.
 */
export function decideStatementLine(id: string, payload: DecideReviewPayload) {
  if (!SAFE_ID.test(id)) throw new Error('invalid review item id')
  return api.patch<unknown>(`/financial/review-items/${id}`, {
    action: 'decide',
    outcome: payload.outcome,
    owner_id: payload.owner_id || undefined,
    category: payload.category || undefined,
    method: payload.method || undefined,
    note: payload.note?.trim() || undefined,
  })
}

/**
 * GET /users (tenant-scoped): the active agency staff an item can be assigned
 * to, by name (owners, renters and vendors have accounts too: never offered).
 * The old app's useTeamMembers reads the same list.
 */
export async function listTeamMembers(signal?: AbortSignal): Promise<TeamMember[]> {
  const data = await api.get<ApiPaginatedData<ApiUserListItem>>('/users', {
    query: { page: 1, page_size: 100 },
    signal,
  })
  return toPaginated(data)
    .items.filter((u) => {
      const profile = normalizeProfile(u.ui_profile)
      return !!profile && AGENCY_PROFILES.includes(profile) && (u.status ?? 'active') === 'active'
    })
    .map((u) => ({
      id: u.id,
      name: [u.first_name, u.last_name].filter(Boolean).join(' ').trim() || u.email?.trim() || '',
    }))
    .filter((m) => m.id && m.name)
    .sort((a, b) => a.name.localeCompare(b.name))
}

/** GET /payment-destinations?payee_type&payee_id: the payee's accounts (numbers masked). */
export async function listDestinations(
  payeeType: PayeeType,
  payeeId: string,
  signal?: AbortSignal,
) {
  if (!SAFE_ID.test(payeeId)) return []
  const data = await api.get<{ items: PaymentDestination[] | null } | null>(
    '/payment-destinations',
    { query: { payee_type: payeeType, payee_id: payeeId }, signal },
  )
  return (data?.items ?? []).filter((d) => d.active !== false)
}

/** POST /payment-destinations: a new account for the payee. */
export function createDestination(payload: CreateDestinationPayload) {
  return api.post<PaymentDestination>('/payment-destinations', payload)
}

/**
 * GET /disbursements (financial:read): one page of disbursements in the given
 * statuses (comma-separated, as the Payment Center tabs ask), newest first.
 * `q` searches the notes.
 */
export async function listDisbursements(filters: DisbursementListFilters, signal?: AbortSignal) {
  const data = await api.get<DisbursementPage>('/disbursements', {
    query: {
      status: filters.statuses.join(',') || undefined,
      payee_type: filters.payeeType || undefined,
      q: filters.q?.trim() || undefined,
      paid_from: filters.paidFrom || undefined,
      paid_to: filters.paidTo || undefined,
      page: filters.page,
      page_size: filters.pageSize,
    },
    signal,
  })
  return { ...data, items: data.items ?? [] }
}

/** GET /disbursements/kpis?payee_type=: counts and totals per open step. */
export function getDisbursementKpis(payeeType = '', signal?: AbortSignal) {
  return api.get<DisbursementKpis>('/disbursements/kpis', {
    query: { payee_type: payeeType || undefined },
    signal,
  })
}

/** GET /disbursements/{id}: one disbursement, any payee, with its timeline, ledger legs and bills. */
export function getDisbursement(id: string, signal?: AbortSignal) {
  if (!SAFE_ID.test(id)) throw new Error('invalid disbursement id')
  return api.get<ApiDisbursementRow>(`/disbursements/${id}`, { signal })
}

/**
 * PATCH /expenses/{id} {action: 'mark-paid'} (expenses:update): a bill paid
 * outside the app (cash, the vendor's own terminal…), with the day, how and
 * the reference.
 */
export function markBillPaid(expenseId: string, payload: MarkBillPaidPayload) {
  if (!SAFE_ID.test(expenseId)) throw new Error('invalid expense id')
  return api.patch<unknown>(`/expenses/${expenseId}`, {
    action: 'mark-paid',
    paid_at: payload.paidAt,
    channel: payload.channel || undefined,
    channel_detail: payload.channelDetail?.trim() || undefined,
    payment_reference: payload.reference?.trim() || undefined,
  })
}

/** Every page of a list, 100 at a time (the most the API serves), up to 50 pages. */
async function allPages<T>(
  fetchPage: (page: number) => Promise<ApiPaginatedData<T>>,
): Promise<T[]> {
  const all: T[] = []
  for (let page = 1; page <= 50; page++) {
    const data = await fetchPage(page)
    const items = data.items ?? []
    all.push(...items)
    if (!data.has_next || items.length === 0) break
  }
  return all
}

/** GET /expenses?status=approved: bills a vendor payment can pay. */
export function listApprovedBills(signal?: AbortSignal) {
  return allPages((page) =>
    api.get<ApiPaginatedData<ApprovedBill>>('/expenses', {
      query: { status: 'approved', page, limit: 100 },
      signal,
    }),
  )
}

/**
 * GET /expenses?status=paid (History): supplier bills paid outside a
 * disbursement, paid between `paidFrom` and `paidTo` (YYYY-MM-DD, inclusive),
 * with the total of every bill in the period.
 */
export async function listPaidBills(filters: PaidBillFilters, signal?: AbortSignal) {
  const data = await api.get<PaidBillPage>('/expenses', {
    query: {
      status: 'paid',
      paid_from: filters.paidFrom || undefined,
      paid_to: filters.paidTo || undefined,
      page: filters.page,
      limit: filters.pageSize,
    },
    signal,
  })
  return { ...data, items: data.items ?? [] }
}

/** GET /vendors?status=active: vendors, including those with nothing approved to pay. */
export function listActiveVendors(signal?: AbortSignal) {
  return allPages((page) =>
    api.get<ApiPaginatedData<ApiVendor>>('/vendors', {
      query: { status: 'active', page, limit: 100 },
      signal,
    }),
  )
}

/** GET /renters?q=: renters by name, company, email, phone or code (any status: refunds go to former renters too). */
export async function searchRenters(search: string, signal?: AbortSignal) {
  const data = await api.get<{ renter_profiles: ApiRenterOption[] | null }>('/renters', {
    query: { q: search || undefined, page: 1, page_size: 15 },
    signal,
  })
  return data.renter_profiles ?? []
}

/**
 * The translation key for a failed payout write. The backend's codes
 * (INSUFFICIENT_CLEARED_FUNDS, batch_owner_owes_agency…) have their own
 * sentence when we know them; anything else a plain one.
 */
export function payoutErrorKey(error: unknown, te: (key: string) => boolean): string {
  if (isApiError(error)) {
    if (error.status === 403) return 'payouts.errors.forbidden'
    if (error.code === 'network_error') return 'payouts.errors.network'
    const key = `payouts.errors.codes.${error.code}`
    if (error.code && te(key)) return key
  }
  return 'payouts.errors.generic'
}
