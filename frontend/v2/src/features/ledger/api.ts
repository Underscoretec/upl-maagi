import { api } from '@/lib/api'
import { isApiError } from '@/lib/api/errors'
import type {
  AccountFilters,
  AccountStats,
  AccountsPage,
  AccountType,
  AgencyStats,
  EntriesPage,
  EntryFilters,
  OwnerAccount,
  PeriodSummary,
  RenterAccount,
  SettlementAction,
  TransactionLeg,
} from './types'

export const ledgerKeys = {
  all: ['ledger'] as const,
  accounts: (type: AccountType, filters: AccountFilters) =>
    ['ledger', type, 'list', filters] as const,
  stats: (type: 'renter' | 'owner' | 'agency') => ['ledger', type, 'stats'] as const,
  summary: (from: string, to: string) => ['ledger', 'agency', 'summary', from, to] as const,
  agencyEntries: (filters: EntryFilters) => ['ledger', 'agency', 'entries', filters] as const,
  account: (type: AccountType, id: string) => ['ledger', type, 'account', id] as const,
  entries: (type: AccountType, id: string, filters: EntryFilters) =>
    ['ledger', type, 'entries', id, filters] as const,
  legs: (transactionId: string) => ['ledger', 'legs', transactionId] as const,
}

const at = (id: string) => encodeURIComponent(id)
const PLURAL: Record<AccountType, string> = { renter: 'renters', owner: 'owners' }

function page<T>(
  data: Partial<AccountsPage<T>> | null,
  filters: { page: number; pageSize: number },
) {
  return {
    accounts: data?.accounts ?? [],
    total_count: data?.total_count ?? 0,
    page: data?.page ?? filters.page,
    page_size: data?.page_size ?? filters.pageSize,
    total_pages: data?.total_pages ?? 0,
  }
}

/**
 * One page of renter or owner accounts (GET /accounts/renters|owners,
 * financial:read). The dates are the account's last activity, as the backend
 * reads them; amounts are on the balance, either sign.
 */
export async function listAccounts<T extends RenterAccount | OwnerAccount>(
  type: AccountType,
  filters: AccountFilters,
  signal?: AbortSignal,
): Promise<AccountsPage<T>> {
  const data = await api.get<Partial<AccountsPage<T>> | null>(`/accounts/${PLURAL[type]}`, {
    query: {
      q: filters.search.trim() || undefined,
      status: filters.status || undefined,
      property_code: filters.propertyCode.trim() || undefined,
      renter_code: type === 'renter' ? filters.renterCode.trim() || undefined : undefined,
      date_from: filters.from || undefined,
      date_to: filters.to || undefined,
      amount_min: filters.amountMin,
      amount_max: filters.amountMax,
      page: filters.page,
      page_size: filters.pageSize,
    },
    signal,
  })
  return page(data, filters)
}

/** How many accounts in each status, and what is owed (GET /accounts/renters|owners/stats). */
export async function getAccountStats(
  type: AccountType,
  signal?: AbortSignal,
): Promise<AccountStats> {
  const data = await api.get<Partial<AccountStats> | null>(`/accounts/${PLURAL[type]}/stats`, {
    signal,
  })
  return {
    counts_by_status: data?.counts_by_status ?? {},
    total_count: data?.total_count ?? 0,
    total_outstanding: data?.total_outstanding,
    total_owed: data?.total_owed,
  }
}

/** The agency's balance and the trust cash, with where it is held (GET /accounts/agency/stats). */
export async function getAgencyStats(signal?: AbortSignal): Promise<AgencyStats | null> {
  return api.get<AgencyStats | null>('/accounts/agency/stats', { signal })
}

/**
 * Commission, fees, outflow and the cash in and out for a period
 * (GET /accounts/agency/period-summary). The backend reads both days or
 * neither: one day alone gives the month so far, so it is sent only in pairs.
 */
export async function getPeriodSummary(
  from: string,
  to: string,
  signal?: AbortSignal,
): Promise<PeriodSummary | null> {
  const pair = from && to
  return api.get<PeriodSummary | null>('/accounts/agency/period-summary', {
    query: { date_from: pair ? from : undefined, date_to: pair ? to : undefined },
    signal,
  })
}

function entryQuery(filters: EntryFilters) {
  return {
    date_from: filters.from || undefined,
    date_to: filters.to || undefined,
    category: filters.category || undefined,
    entry_type: filters.entryType || undefined,
    source_type: filters.sourceType || undefined,
    q: filters.search.trim() || undefined,
    property_code: filters.propertyCode.trim() || undefined,
    counterparty_account_id: filters.counterparty || undefined,
    amount_min: filters.amountMin,
    amount_max: filters.amountMax,
    page: filters.page,
    page_size: filters.pageSize,
  }
}

function entriesPage(data: Partial<EntriesPage> | null, filters: EntryFilters): EntriesPage {
  return {
    entries: data?.entries ?? [],
    total_count: data?.total_count ?? 0,
    page: data?.page ?? filters.page,
    page_size: data?.page_size ?? filters.pageSize,
    total_pages: data?.total_pages ?? 0,
    credit_balance: data?.credit_balance,
    credit_entries: data?.credit_entries ?? [],
  }
}

/** The agency's own entries, newest first (GET /accounts/agency/ledger). */
export async function listAgencyEntries(filters: EntryFilters, signal?: AbortSignal) {
  const data = await api.get<Partial<EntriesPage> | null>('/accounts/agency/ledger', {
    query: entryQuery(filters),
    signal,
  })
  return entriesPage(data, filters)
}

/** One account (GET /accounts/renters|owners/{id}). */
export async function getAccount<T extends RenterAccount | OwnerAccount>(
  type: AccountType,
  id: string,
  signal?: AbortSignal,
): Promise<T> {
  return api.get<T>(`/accounts/${PLURAL[type]}/${at(id)}`, { signal })
}

/** One account's entries, newest first, each with the balance after it. */
export async function listAccountEntries(
  type: AccountType,
  id: string,
  filters: EntryFilters,
  signal?: AbortSignal,
) {
  const data = await api.get<Partial<EntriesPage> | null>(
    `/accounts/${PLURAL[type]}/${at(id)}/ledger`,
    { query: entryQuery(filters), signal },
  )
  return entriesPage(data, filters)
}

/** Every leg of one transaction (GET /transactions/{id}/legs). */
export async function listLegs(
  transactionId: string,
  signal?: AbortSignal,
): Promise<TransactionLeg[]> {
  const data = await api.get<{ legs?: TransactionLeg[] | null } | null>(
    `/transactions/${at(transactionId)}/legs`,
    { signal },
  )
  return data?.legs ?? []
}

/** A renter account's settlement step (PATCH /accounts/renters/{id}, financial:update). */
export async function settleRenterAccount(
  id: string,
  body: SettlementAction,
): Promise<RenterAccount> {
  return api.patch<RenterAccount>(`/accounts/renters/${at(id)}`, body)
}

/** The message for a failed call: a known code, else the fallback. */
export function ledgerErrorKey(error: unknown, te: (key: string) => boolean, fallback: string) {
  if (isApiError(error)) {
    if (error.status === 403) return 'ledger.errors.forbidden'
    if (error.code === 'network_error') return 'ledger.errors.network'
    const key = `ledger.errors.codes.${error.code}`
    if (error.code && te(key)) return key
  }
  return fallback
}
