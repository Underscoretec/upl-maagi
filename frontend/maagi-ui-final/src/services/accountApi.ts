import type { AxiosInstance } from 'axios'
import { apiClient } from './apiClient'
import type {
  RenterAccount,
  OwnerAccount,
  LedgerEntry,
  RenterAccountsListResponse,
  OwnerAccountsListResponse,
  RenterAccountStats,
  OwnerAccountStats,
  LedgerEntriesListResponse,
  CreateRenterAccountRequest,
  CreateOwnerAccountRequest,
  InitiateSettlementRequest,
  WriteOffRequest,
  EscalateRequest,
  PostChargeRequest,
  PostPaymentRequest,
  AgencyAccount,
  AgencyLedgerListResponse,
  AgencyStats,
  PostAgencyIncomeRequest,
  PostAgencyExpenseRequest,
} from '@/types/account'

const client: AxiosInstance = apiClient

const BASE = '/accounts'

/** Backend returns { success, message, data }. Axios response.data is that; payload is response.data.data */
function getData<T>(response: { data?: { data?: T } }): T {
  const inner = response.data?.data
  if (inner === undefined) return response.data as unknown as T
  return inner as T
}

// --- Renter accounts ---

/** List renter accounts. Backend: GET /api/v1/accounts/renters?status=&property_id=&page=&page_size= */
export async function listRenterAccounts(params: {
  page?: number
  page_size?: number
  status?: string
  property_id?: string
}): Promise<RenterAccountsListResponse> {
  const response = await client.get(`${BASE}/renters`, { params })
  // Backend now returns { items, total, page, page_size, total_pages }; legacy
  // responses used { accounts, total_count, ... }. Accept both shapes.
  const res = getData<Partial<RenterAccountsListResponse> & { items?: RenterAccount[]; total?: number }>(response)
  const accounts = (res?.items as RenterAccount[] | undefined) ?? res?.accounts ?? []
  const total_count = res?.total_count ?? res?.total ?? accounts.length
  const out: RenterAccountsListResponse = {
    accounts,
    total_count,
    page: res?.page ?? 1,
    page_size: res?.page_size ?? 20,
    total_pages: res?.total_pages ?? 1,
  }
  if (out.total_pages == null || out.total_pages < 1) {
    out.total_pages = Math.ceil(out.total_count / out.page_size) || 1
  }
  return out
}

export async function getRenterAccountStats(): Promise<RenterAccountStats> {
  const response = await client.get(`${BASE}/renters/stats`)
  return getData<RenterAccountStats>(response)
}

export async function getRenterAccount(id: string): Promise<RenterAccount> {
  const response = await client.get(`${BASE}/renters/${id}`)
  return getData<RenterAccount>(response)
}

/** Create renter account. Backend expects security_deposit in minor units (int64). */
export async function createRenterAccount(body: CreateRenterAccountRequest): Promise<RenterAccount> {
  const response = await client.post(`${BASE}/renters`, body)
  return getData<RenterAccount>(response)
}

export async function initiateRenterSettlement(
  id: string,
  body: InitiateSettlementRequest,
): Promise<RenterAccount> {
  const response = await client.post(`${BASE}/renters/${id}/initiate-settlement`, body)
  return getData<RenterAccount>(response)
}

export async function completeRenterSettlement(id: string): Promise<RenterAccount> {
  const response = await client.post(`${BASE}/renters/${id}/complete-settlement`)
  return getData<RenterAccount>(response)
}

export async function writeOffRenterAccount(id: string, body: WriteOffRequest): Promise<RenterAccount> {
  const response = await client.post(`${BASE}/renters/${id}/write-off`, body)
  return getData<RenterAccount>(response)
}

export async function escalateRenterAccount(id: string, body: EscalateRequest): Promise<RenterAccount> {
  const response = await client.post(`${BASE}/renters/${id}/escalate`, body)
  return getData<RenterAccount>(response)
}

/** Get ledger. Backend: page, page_size, from_date (YYYY-MM-DD), to_date (YYYY-MM-DD). */
export async function getRenterLedger(
  id: string,
  params?: { page?: number; page_size?: number; from_date?: string; to_date?: string },
): Promise<LedgerEntriesListResponse> {
  const response = await client.get(`${BASE}/renters/${id}/ledger`, { params })
  const res = getData<LedgerEntriesListResponse>(response)
  const out: LedgerEntriesListResponse = {
    entries: res?.entries ?? [],
    total_count: res?.total_count ?? 0,
    page: res?.page ?? 1,
    page_size: res?.page_size ?? 20,
    total_pages: res?.total_pages ?? 1,
  }
  if (out.total_pages < 1) out.total_pages = Math.ceil(out.total_count / out.page_size) || 1
  return out
}

/** Post charge. Backend expects amount in minor units (int64), occurred_at in RFC3339. */
export async function postRenterLedgerCharge(
  id: string,
  body: PostChargeRequest,
): Promise<LedgerEntry> {
  const response = await client.post(`${BASE}/renters/${id}/ledger/charges`, body)
  return getData<LedgerEntry>(response)
}

/** Post payment. Backend expects amount in minor units (int64), occurred_at in RFC3339. */
export async function postRenterLedgerPayment(
  id: string,
  body: PostPaymentRequest,
): Promise<LedgerEntry> {
  const response = await client.post(`${BASE}/renters/${id}/ledger/payments`, body)
  return getData<LedgerEntry>(response)
}

// --- Owner accounts ---

/** List owner accounts. Backend: GET /api/v1/accounts/owners?status=&page=&page_size= */
export async function listOwnerAccounts(params: {
  page?: number
  page_size?: number
  status?: string
}): Promise<OwnerAccountsListResponse> {
  const response = await client.get(`${BASE}/owners`, { params })
  // Accept both { items, total } (new) and { accounts, total_count } (legacy) shapes.
  const res = getData<Partial<OwnerAccountsListResponse> & { items?: OwnerAccount[]; total?: number }>(response)
  const accounts = (res?.items as OwnerAccount[] | undefined) ?? res?.accounts ?? []
  const total_count = res?.total_count ?? res?.total ?? accounts.length
  const out: OwnerAccountsListResponse = {
    accounts,
    total_count,
    page: res?.page ?? 1,
    page_size: res?.page_size ?? 20,
    total_pages: res?.total_pages ?? 1,
  }
  if (out.total_pages < 1) out.total_pages = Math.ceil(out.total_count / out.page_size) || 1
  return out
}

export async function getOwnerAccountStats(): Promise<OwnerAccountStats> {
  const response = await client.get(`${BASE}/owners/stats`)
  return getData<OwnerAccountStats>(response)
}

export async function getOwnerPendingPayout(params?: {
  page?: number
  page_size?: number
}): Promise<{ accounts: OwnerAccount[]; total_count: number; page: number; page_size: number; total_pages: number }> {
  const response = await client.get(`${BASE}/owners/pending-payout`, { params })
  const res = getData<{ accounts?: OwnerAccount[]; total_count?: number; page?: number; page_size?: number; total_pages?: number }>(response)
  const accounts = res?.accounts ?? []
  const total_count = res?.total_count ?? accounts.length
  const page = res?.page ?? 1
  const page_size = res?.page_size ?? 20
  const total_pages = res?.total_pages ?? (Math.ceil(total_count / page_size) || 1)
  return { accounts, total_count, page, page_size, total_pages }
}

export async function getOwnerAccount(id: string): Promise<OwnerAccount> {
  const response = await client.get(`${BASE}/owners/${id}`)
  return getData<OwnerAccount>(response)
}

export async function createOwnerAccount(body: CreateOwnerAccountRequest): Promise<OwnerAccount> {
  const response = await client.post(`${BASE}/owners`, body)
  return getData<OwnerAccount>(response)
}

/** Get owner ledger. Backend: page, page_size. */
export async function getOwnerLedger(
  id: string,
  params?: { page?: number; page_size?: number },
): Promise<LedgerEntriesListResponse> {
  const response = await client.get(`${BASE}/owners/${id}/ledger`, { params })
  const res = getData<LedgerEntriesListResponse>(response)
  const out: LedgerEntriesListResponse = {
    entries: res?.entries ?? [],
    total_count: res?.total_count ?? 0,
    page: res?.page ?? 1,
    page_size: res?.page_size ?? 20,
    total_pages: res?.total_pages ?? 1,
  }
  if (out.total_pages < 1) out.total_pages = Math.ceil(out.total_count / out.page_size) || 1
  return out
}

// --- Agency account (one per tenant) ---

/** Backend: GET /api/v1/accounts/agency — response wraps in { data: { account: {...} } } */
export async function getAgencyAccount(): Promise<AgencyAccount> {
  const response = await client.get(`${BASE}/agency`)
  const raw = getData<AgencyAccount | { account: AgencyAccount }>(response)
  // Unwrap if nested under "account" key
  if (raw && typeof raw === 'object' && 'account' in raw && (raw as { account: AgencyAccount }).account) {
    return (raw as { account: AgencyAccount }).account
  }
  return raw as AgencyAccount
}

/** Backend: GET /api/v1/accounts/agency/ledger?page=&page_size= */
export async function getAgencyLedger(params?: {
  page?: number
  page_size?: number
  from_date?: string
  to_date?: string
}): Promise<AgencyLedgerListResponse> {
  const response = await client.get(`${BASE}/agency/ledger`, { params })
  const res = getData<AgencyLedgerListResponse>(response)
  return {
    entries: res?.entries ?? [],
    total: res?.total ?? 0,
    page: res?.page ?? 1,
    limit: res?.limit ?? 20,
  }
}

/** Backend: GET /api/v1/accounts/agency/stats */
export async function getAgencyStats(): Promise<AgencyStats> {
  const response = await client.get(`${BASE}/agency/stats`)
  return getData<AgencyStats>(response)
}

/** Backend expects only: amount (int64), currency?, category?, description, occurred_at?, property_id?, notes? */
function buildAgencyLedgerBody(p: PostAgencyIncomeRequest): Record<string, unknown> {
  const out: Record<string, unknown> = {
    amount: p.amount,
    description: p.description,
  }
  if (p.currency != null && p.currency !== '') out.currency = p.currency
  if (p.category != null && p.category !== '') out.category = p.category
  if (p.occurred_at != null && p.occurred_at !== '') out.occurred_at = p.occurred_at
  if (p.property_id != null && p.property_id !== '') out.property_id = p.property_id
  if (p.notes != null && p.notes !== '') out.notes = p.notes
  return out
}

/** Backend: POST /api/v1/accounts/agency/ledger/income (amount in minor units) */
export async function postAgencyIncome(body: PostAgencyIncomeRequest): Promise<LedgerEntry> {
  const response = await client.post(`${BASE}/agency/ledger/income`, buildAgencyLedgerBody(body))
  return getData<LedgerEntry>(response)
}

/** Backend: POST /api/v1/accounts/agency/ledger/expense (amount in minor units) */
export async function postAgencyExpense(body: PostAgencyExpenseRequest): Promise<LedgerEntry> {
  const response = await client.post(`${BASE}/agency/ledger/expense`, buildAgencyLedgerBody(body))
  return getData<LedgerEntry>(response)
}

export const accountApi = {
  listRenterAccounts,
  getRenterAccountStats,
  getRenterAccount,
  createRenterAccount,
  initiateRenterSettlement,
  completeRenterSettlement,
  writeOffRenterAccount,
  escalateRenterAccount,
  getRenterLedger,
  postRenterLedgerCharge,
  postRenterLedgerPayment,
  listOwnerAccounts,
  getOwnerAccountStats,
  getOwnerPendingPayout,
  getOwnerAccount,
  createOwnerAccount,
  getOwnerLedger,
  getAgencyAccount,
  getAgencyLedger,
  getAgencyStats,
  postAgencyIncome,
  postAgencyExpense,
}
