import type { ApiLeaseListItem } from '@/features/leases/types'
import { api, ApiError, isApiError } from '@/lib/api'
import { neutralizeCell, parseCsv, toCsv } from '@/lib/csv'
import { readBlobText } from '@/lib/download'
import { isDay } from './schemas'
import type {
  toCreateRenterPayload,
  toEmploymentPayload,
  toFinancialPayload,
  toIdentityPayload,
  toUpdateRenterPayload,
} from './payload'
import {
  isTypeCode,
  RENTER_STATUSES,
  type ApiRenter,
  type ApiRenterIdentity,
  type ApiRenterListItem,
  type ApiRenterStatement,
  type ApiRenterSummary,
  type RenterListFilters,
  type StatementFilters,
} from './types'

export const RENTERS_PAGE_SIZE = 25
/** Rows of a renter's leases. */
export const RENTER_TAB_PAGE_SIZE = 20

export const renterKeys = {
  all: ['renters'] as const,
  lists: () => [...renterKeys.all, 'list'] as const,
  list: (filters: RenterListFilters) => [...renterKeys.lists(), filters] as const,
  detail: (id: string) => [...renterKeys.all, 'detail', id] as const,
  identity: (id: string) => [...renterKeys.detail(id), 'identity'] as const,
  /**
   * Numbers in clear. Outside `all` on purpose: reloading renters must not read
   * them again, as every read is audited.
   */
  identityFull: (id: string) => ['renter-identity-full', id] as const,
  leases: (id: string, page: number) => [...renterKeys.detail(id), 'leases', page] as const,
  statement: (id: string, filters: StatementFilters, locale: string) =>
    [...renterKeys.detail(id), 'statement', filters, locale] as const,
}

/* ---------------- ids ---------------- */

/** One safe path segment: an empty id or `../` must not reach another route. */
const SAFE_ID = /^[A-Za-z0-9_-]+$/
export const isRenterId = (id: unknown): id is string => typeof id === 'string' && SAFE_ID.test(id)

function safeId(id: string): string {
  if (!isRenterId(id)) throw new ApiError(400, 'invalid_id', 'Invalid id')
  return id
}
const renterPath = (id: string, suffix = '') => `/renters/${safeId(id)}${suffix}`

/* ---------------- list and detail ---------------- */

/** The server sends the ID number in clear with every renter: it stops here. */
function withoutIdNumber<T extends object>(renter: T): T {
  const copy = { ...renter } as T & {
    government_id?: unknown
    id_number?: unknown
    id_number_masked?: string
  }
  const number = copy.id_number ?? copy.government_id
  if (typeof number === 'string' && number) copy.id_number_masked = maskNumber(number)
  delete copy.government_id
  delete copy.id_number
  return copy
}
const maskNumber = (number: string) => `****${number.length > 4 ? number.slice(-4) : ''}`

const oneOf = <T extends string>(values: readonly T[], value?: string) =>
  value && (values as readonly string[]).includes(value) ? (value as T) : undefined

/** GET /renters. An unknown filter value is dropped, not sent (400 INVALID_QUERY). */
export async function listRenters(filters: RenterListFilters, signal?: AbortSignal) {
  const data = await api.get<{
    renter_profiles: ApiRenterListItem[] | null
    total: number
    page: number
    page_size: number
    summary?: ApiRenterSummary
  }>('/renters', {
    query: {
      page: filters.page,
      page_size: filters.pageSize,
      q: filters.search?.trim().slice(0, 100) || undefined,
      status: oneOf(RENTER_STATUSES, filters.status),
      type: isTypeCode(filters.type) ? filters.type : undefined,
    },
    signal,
  })
  const pageSize = data.page_size || filters.pageSize
  return {
    items: (data.renter_profiles ?? []).map(withoutIdNumber),
    total: data.total ?? 0,
    page: data.page || 1,
    pageSize,
    totalPages: Math.ceil((data.total ?? 0) / pageSize),
    summary: data.summary,
  }
}

export async function getRenterDetail(id: string, signal?: AbortSignal): Promise<ApiRenter> {
  const data = await api.get<{ renter?: ApiRenter }>(renterPath(id), { signal })
  if (!data?.renter) throw new ApiError(502, 'invalid_response', 'No renter in the answer')
  return withoutIdNumber(data.renter)
}

/* ---------------- writes ----------------
 * They resolve to nothing: the answers carry the ID number, and screens
 * re-read the renter after a write.
 */

/**
 * POST /renters. The docs mark `user_id` required; the old app sends none, and
 * a browser cannot make one up, so none is sent.
 */
export async function createRenter(payload: ReturnType<typeof toCreateRenterPayload>) {
  const data = await api.post<{ renter?: { id?: string } }>('/renters', payload)
  return data?.renter?.id
}

export async function updateRenter(id: string, payload: ReturnType<typeof toUpdateRenterPayload>) {
  await api.put(renterPath(id), payload)
}

/** PATCH /renters/:id with the tax number alone: the other details stay as they are. */
export async function setRenterTaxNumber(id: string, value: string) {
  await api.patch(renterPath(id), { tax_number: value.trim().toUpperCase().replace(/\s+/g, ' ') })
}

/** PATCH /renters/:id with the postal address alone. */
export async function setRenterPostalAddress(
  id: string,
  postal_address: { fields?: Record<string, string> },
) {
  await api.patch(renterPath(id), { postal_address })
}

export async function verifyRenter(id: string, notes?: string) {
  await api.patch(renterPath(id), { action: 'verify', notes: notes?.trim() || undefined })
}

/** DELETE /renters/:id: a soft delete; 409 while the renter has active leases. */
export async function deleteRenter(id: string) {
  await api.delete(renterPath(id))
}

export async function setRenterEmployment(
  id: string,
  payload: ReturnType<typeof toEmploymentPayload>,
) {
  await api.put(renterPath(id, '/employment'), payload)
}

export async function setRenterFinancial(
  id: string,
  payload: ReturnType<typeof toFinancialPayload>,
) {
  await api.put(renterPath(id, '/financial'), payload)
}

/* ---------------- identity ---------------- */

type IdentityAnswer = { identity?: ApiRenterIdentity | null } | null

/** null when the renter has no identity to read (404). The number comes masked. */
export async function getRenterIdentity(id: string, signal?: AbortSignal) {
  try {
    const data = await api.get<IdentityAnswer>(renterPath(id, '/identity'), { signal })
    return data?.identity ?? null
  } catch (error) {
    if (isApiError(error) && error.status === 404) return null
    throw error
  }
}

/** Numbers in clear; 403 unless the role allows it. The server audits each read. */
export async function getRenterIdentityFull(id: string, signal?: AbortSignal) {
  const data = await api.get<IdentityAnswer>(renterPath(id, '/identity/full'), { signal })
  return data?.identity ?? null
}

export async function updateRenterIdentity(
  id: string,
  payload: ReturnType<typeof toIdentityPayload>,
) {
  await api.put(renterPath(id, '/identity'), payload)
}

/* ---------------- leases ---------------- */

/** GET /leases?renter_id=. The docs name the rows `leases`; v2 also reads `items`. */
export async function listRenterLeases(id: string, page: number, signal?: AbortSignal) {
  const data = await api.get<{
    leases?: ApiLeaseListItem[] | null
    items?: ApiLeaseListItem[] | null
    total?: number
    total_pages?: number
  }>('/leases', {
    query: { renter_id: safeId(id), page, page_size: RENTER_TAB_PAGE_SIZE },
    signal,
  })
  return {
    items: data.leases ?? data.items ?? [],
    total: data.total ?? 0,
    totalPages: data.total_pages ?? Math.ceil((data.total ?? 0) / RENTER_TAB_PAGE_SIZE),
  }
}

/* ---------------- account statement ---------------- */

function statementQuery({ leaseId, from, to }: StatementFilters) {
  return {
    lease_id: leaseId && isRenterId(leaseId) ? leaseId : undefined,
    from: from && isDay(from) ? from : undefined,
    to: to && isDay(to) ? to : undefined,
  }
}

/** Needs agency_financials:view. Without an active lease, a lease_id is required. */
export function getRenterStatement(id: string, filters: StatementFilters, signal?: AbortSignal) {
  return api.get<ApiRenterStatement>(renterPath(id, '/account-statement'), {
    query: statementQuery(filters),
    signal,
  })
}

/** The statement as HTML: show it only in a sandboxed iframe, never with v-html. */
export async function getRenterStatementPreview(
  id: string,
  filters: StatementFilters,
  signal?: AbortSignal,
) {
  const html = await api.get<unknown>(renterPath(id, '/account-statement/preview'), {
    query: statementQuery(filters),
    signal,
  })
  if (typeof html !== 'string' || !html.trimStart().startsWith('<')) {
    throw new ApiError(502, 'invalid_response', 'The preview is not HTML')
  }
  return html
}

/* ---------------- portal invitation ---------------- */

export async function inviteRenter(id: string) {
  await api.post('/invitations', { party_type: 'renter', party_id: safeId(id) })
}

async function invitationAction(id: string, action: 'resend' | 'revoke') {
  await api.patch(`/invitations/${safeId(id)}`, { party_type: 'renter', action })
}
export const resendRenterInvitation = (id: string) => invitationAction(id, 'resend')
export const revokeRenterInvitation = (id: string) => invitationAction(id, 'revoke')

/* ---------------- export ---------------- */

/** Identity columns never leave the app. */
const DROPPED_COLUMNS = ['id_type', 'id_number']
const PHONE_COLUMNS = ['phone', 'secondary_phone']
const PLAIN_PHONE = /^\+?[\d ]+$/

/**
 * GET /renters/export: every renter (the server ignores the filters). Before it
 * is offered for download, the ID columns are removed, text that a spreadsheet
 * would run as a formula is defused, and a UTF-8 mark is added for Excel.
 */
export async function exportRentersCsv(signal?: AbortSignal): Promise<Blob> {
  const blob = await api.blob('/renters/export', { signal })
  const invalid = () => new ApiError(502, 'export_invalid', 'The answer is not a CSV file')
  if (blob.type && !/csv|text\/plain/i.test(blob.type)) throw invalid()

  const rows = parseCsv((await readBlobText(blob)).replace(/^\uFEFF/, ''))
  const header = rows[0]
  if (!header?.includes('renter_id')) throw invalid()
  const kept = header.flatMap((name, i) => (DROPPED_COLUMNS.includes(name) ? [] : [i]))
  const safe = rows.map((row, r) =>
    kept.map((i) => {
      const cell = row[i] ?? ''
      if (r === 0 || (PHONE_COLUMNS.includes(header[i]!) && PLAIN_PHONE.test(cell))) return cell
      return neutralizeCell(cell)
    }),
  )
  return new Blob(['\uFEFF', toCsv(safe)], { type: 'text/csv;charset=utf-8' })
}

/**
 * POST /documents/generate: a PDF of the statement. Each call creates a new
 * numbered document, so call it only when asked and keep the id.
 */
export async function generateStatementDocument(
  id: string,
  title: string,
  filters: StatementFilters,
  language: string,
) {
  const { lease_id, from, to } = statementQuery(filters)
  const data = await api.post<{ document_id?: string }>('/documents/generate', {
    document_type: 'renter_account_statement',
    title,
    entity_ref: `renter:${safeId(id)}`,
    language,
    data: { ...(lease_id && { lease_id }), ...(from && { from }), ...(to && { to }) },
  })
  if (!isRenterId(data?.document_id)) {
    throw new ApiError(502, 'invalid_response', 'No document in the answer')
  }
  return data.document_id
}

export const PDF_RETRY_MS = 3000
const PDF_TRIES = 10

/** GET /documents/:id/content, waiting while the server still renders the PDF. */
export async function getDocumentPdf(documentId: string, signal?: AbortSignal): Promise<Blob> {
  for (let attempt = 1; ; attempt++) {
    try {
      const blob = await api.blob(`/documents/${safeId(documentId)}/content`, { signal })
      // Shown in a frame of this origin: nothing but a PDF may get there.
      if (!blob.type.includes('pdf')) {
        throw new ApiError(502, 'invalid_response', 'The document is not a PDF')
      }
      return blob
    } catch (error) {
      const preparing = isApiError(error) && error.code === 'document_preparing'
      if (!preparing || attempt >= PDF_TRIES || signal?.aborted) throw error
      await new Promise((resolve) => setTimeout(resolve, PDF_RETRY_MS))
    }
  }
}
