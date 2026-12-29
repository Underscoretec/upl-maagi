/**
 * DGI account statements (P0.4f) and the payments recorded outside the Payment Center. Wire is snake_case.
 */
import { apiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'
import type { Paged } from '@/features/property-tax/utils/taxFiles'
import type { Statement, StatementDraftBody, StatementRowInput, StatementAmounts } from '@/features/property-tax/utils/taxStatements'
import type { RecordedPayment } from '@/features/property-tax/utils/taxOutsidePayments'

function normalize(s: Statement): Statement {
  return {
    ...s,
    rows: (s.rows ?? []).map((r) => ({ ...r, differences: r.differences ?? [] })),
    payments: (s.payments ?? []).map((p) => ({ ...p, differences: p.differences ?? [] })),
    withholdings: s.withholdings ?? [],
    read_issues: s.read_issues ?? []
  }
}

export interface StatementFilters {
  owner_id?: string
  taxpayer_profile_id?: string
  status?: 'draft' | 'recorded' | ''
  /** true: statements without their file; false: with it. */
  file_missing?: boolean
  page?: number
  page_size?: number
}

export const taxStatementApi = {
  async list(filters: StatementFilters = {}): Promise<Paged<Statement>> {
    const response = await apiClient.get<ApiResponse<Paged<Statement>>>('/tax/account-statements', {
      params: { ...filters, status: filters.status || undefined }
    })
    const data = handleApiResponse(response)
    return { ...data, items: (data?.items ?? []).map(normalize) }
  },

  async get(id: string): Promise<Statement> {
    const response = await apiClient.get<ApiResponse<Statement>>(`/tax/account-statements/${id}`)
    return normalize(handleApiResponse(response))
  },

  async create(body: StatementDraftBody): Promise<Statement> {
    const response = await apiClient.post<ApiResponse<Statement>>('/tax/account-statements', body)
    return normalize(handleApiResponse(response))
  },

  /** Edits a draft: the fields given replace what is stored, rows replace all the rows. */
  async update(
    id: string,
    body: { account_number?: string; statement_at?: string; tax_label?: string; file_id?: string; total?: StatementAmounts; rows?: StatementRowInput[] }
  ): Promise<Statement> {
    const response = await apiClient.patch<ApiResponse<Statement>>(`/tax/account-statements/${id}`, body)
    return normalize(handleApiResponse(response))
  },

  async record(id: string): Promise<Statement> {
    const response = await apiClient.patch<ApiResponse<Statement>>(`/tax/account-statements/${id}`, { action: 'record' })
    return normalize(handleApiResponse(response))
  },

  /** Attaches or replaces the file of a draft or a recorded statement; nothing else changes. */
  async attachFile(id: string, fileId: string): Promise<Statement> {
    const response = await apiClient.patch<ApiResponse<Statement>>(`/tax/account-statements/${id}`, { action: 'attach_file', file_id: fileId })
    return normalize(handleApiResponse(response))
  },

  /** Reads the draft's attached PDF downloaded from the DGI and replaces its content with what the file holds. */
  async readFile(id: string): Promise<Statement> {
    const response = await apiClient.patch<ApiResponse<Statement>>(`/tax/account-statements/${id}`, { action: 'read_file' })
    return normalize(handleApiResponse(response))
  },

  /** Resolves the differences of one row of a recorded statement; the statement's file must be attached. */
  async resolveDifference(id: string, rowId: string, outcome: string, note: string): Promise<Statement> {
    const response = await apiClient.patch<ApiResponse<Statement>>(`/tax/account-statements/${id}`, {
      action: 'resolve_difference',
      row_id: rowId,
      outcome,
      note
    })
    return normalize(handleApiResponse(response))
  },

  async fileUrl(fileId: string): Promise<string> {
    const response = await apiClient.get<ApiResponse<{ url?: string } | string>>(`/files/${fileId}/url`)
    const data = handleApiResponse(response)
    return typeof data === 'string' ? data : data?.url || ''
  }
}

export interface TaxpayerOption {
  /** The taxpayer profile's id. */
  profile_id: string
  owner_id: string
  name: string
  salutation: string
  last4: string
  /** The owner's code on the profile. */
  code: string
  /** The search the server matched this taxpayer on, kept so the menu's own filter does not hide it. */
  matched: string
}

const TAXPAYER_PAGE = 50

/**
 * The tenant's taxpayer profiles matching a search (the owner's name or code, searched by the server), for
 * picking the account a statement belongs to. Without a search, the first page.
 */
export async function listTaxpayers(search = ''): Promise<TaxpayerOption[]> {
  const params: Record<string, string | number> = { page: 1, page_size: TAXPAYER_PAGE }
  if (search.trim()) params.search = search.trim()
  const response = await apiClient.get<
    ApiResponse<Paged<{ id: string; owner_id: string; owner_code?: string | null; owner_name?: string; owner_salutation?: string | null; account_number_last4?: string; status?: string }>>
  >('/tax/accounts', { params })
  const data = handleApiResponse(response)
  const out: TaxpayerOption[] = []
  for (const a of data?.items ?? []) {
    if (a.status && a.status !== 'active') continue
    out.push({
      profile_id: a.id, owner_id: a.owner_id, name: a.owner_name ?? '', salutation: a.owner_salutation ?? '',
      last4: a.account_number_last4 ?? '', code: a.owner_code ?? '', matched: search.trim()
    })
  }
  return out
}

/** Search strings of a taxpayer option: the owner's code and the search the server matched it on. */
export function taxpayerAliases(p: TaxpayerOption): string[] {
  return [p.code, p.matched].filter((s) => !!s)
}

/** Calls fn with the latest value, waitMs after the last call. */
export function debounced<T>(fn: (v: T) => void, waitMs = 250): (v: T) => void {
  let timer: ReturnType<typeof setTimeout> | undefined
  return (v: T) => {
    if (timer) clearTimeout(timer)
    timer = setTimeout(() => fn(v), waitMs)
  }
}

/** Keeps the chosen taxpayer in a fresh list of options, so a search never drops the current choice. */
export function keepChosen(options: TaxpayerOption[], current: TaxpayerOption[], chosenId: string): TaxpayerOption[] {
  if (!chosenId || options.some((o) => o.profile_id === chosenId)) return options
  const chosen = current.find((o) => o.profile_id === chosenId)
  return chosen ? [chosen, ...options] : options
}

type DossierAction = Record<string, unknown> & { action: string }

/** An action on a tax file that records or cancels a payment made outside the Payment Center. */
export async function patchTaxFile(id: string, body: DossierAction): Promise<RecordedPayment> {
  const response = await apiClient.patch<ApiResponse<RecordedPayment>>(`/tax/dossiers/${id}`, body)
  return handleApiResponse(response)
}

/** Sets the agency's note for the owner on a tax file (empty clears it). */
export async function setTaxFileOwnerNote(id: string, note: string): Promise<void> {
  const response = await apiClient.patch<ApiResponse<unknown>>(`/tax/dossiers/${id}`, { action: 'set_owner_note', owner_note: note })
  handleApiResponse(response)
}

/** Sets the instalment terms printed on a notice; its instalments are rescheduled (P0.2e). */
export async function setNoticeInstalmentTerms(noticeId: string, instalmentTerms: string): Promise<void> {
  const response = await apiClient.patch<ApiResponse<unknown>>(`/tax/notices/${noticeId}`, {
    action: 'set_instalment_terms',
    instalment_terms: instalmentTerms
  })
  handleApiResponse(response)
}

/** Sets the accounting post of a notice. */
export async function setNoticeAccountingPost(noticeId: string, accountingPost: string): Promise<void> {
  const response = await apiClient.patch<ApiResponse<unknown>>(`/tax/notices/${noticeId}`, {
    action: 'set_accounting_post',
    accounting_post: accountingPost
  })
  handleApiResponse(response)
}

export default taxStatementApi
