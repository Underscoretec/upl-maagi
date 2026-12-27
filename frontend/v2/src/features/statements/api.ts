import { api } from '@/lib/api'
import { ApiError, isApiError } from '@/lib/api/errors'
import type {
  DayRange,
  GenerateMonthRun,
  OwnerMonthEstimate,
  OwnerMonthOverview,
  OwnerMonthRow,
  OwnerStatementDetail,
  RenterStatementRow,
  SendMonthRun,
  StatementPreview,
} from './types'

/**
 * Owner statements (Finance › Statements). Every call needs
 * agency_financials:view, writes included (owner_routes.go).
 */

const SAFE_ID = /^[A-Za-z0-9_-]+$/
const MONTH = /^\d{4}-(0[1-9]|1[0-2])$/
const DAY = /^\d{4}-\d{2}-\d{2}$/

function safeId(id: string, what: string): string {
  if (!SAFE_ID.test(id)) throw new ApiError(400, 'invalid_id', `Invalid ${what} id`)
  return id
}
function safeMonth(period: string): string {
  if (!MONTH.test(period)) throw new ApiError(400, 'INVALID_STATEMENT_MONTH', 'Invalid month')
  return period
}
const statementPath = (ownerId: string, statementId: string, rest = '') =>
  `/owners/${safeId(ownerId, 'owner')}/statements/${safeId(statementId, 'statement')}${rest}`

export const statementKeys = {
  all: ['statements'] as const,
  month: (period: string) => [...statementKeys.all, 'month', period] as const,
  estimates: (period: string, ownerIds: readonly string[]) =>
    [...statementKeys.all, 'estimates', period, [...ownerIds].sort().join(',')] as const,
  preview: (ownerId: string, range: DayRange) =>
    [...statementKeys.all, 'preview', ownerId, range.start, range.end] as const,
  detail: (ownerId: string, statementId: string) =>
    [...statementKeys.all, 'detail', ownerId, statementId] as const,
  renters: () => [...statementKeys.all, 'renters'] as const,
}

/** GET /owners/statements: every active owner for the month (YYYY-MM), sorted by name. */
export async function getStatementMonth(period: string, signal?: AbortSignal) {
  const data = await api.get<OwnerMonthOverview>('/owners/statements', {
    query: { period: safeMonth(period) },
    signal,
  })
  return { period: data.period, owners: (data.owners ?? []) as OwnerMonthRow[] }
}

/**
 * POST /owners/statements: the month's statement for every active owner without
 * one (or only `ownerIds`), then the agency's review rules decide which are
 * ready to send and which wait for review.
 */
export function generateStatementMonth(period: string, ownerIds: readonly string[] = []) {
  return api.post<GenerateMonthRun>('/owners/statements', {
    period: safeMonth(period),
    ...(ownerIds.length ? { owner_ids: ownerIds.map((id) => safeId(id, 'owner')) } : {}),
  })
}

/** At most this many owners per estimates call (the backend's limit). */
export const ESTIMATE_LIMIT = 100

/** GET /owners/statements/estimates: each owner's figures for the month, computed now. */
export async function getStatementEstimates(
  period: string,
  ownerIds: readonly string[],
  signal?: AbortSignal,
): Promise<Record<string, OwnerMonthEstimate>> {
  const ids = ownerIds.slice(0, ESTIMATE_LIMIT).map((id) => safeId(id, 'owner'))
  if (ids.length === 0) return {}
  const data = await api.get<{ estimates?: Record<string, OwnerMonthEstimate> | null }>(
    '/owners/statements/estimates',
    { query: { period: safeMonth(period), owner_id: ids }, signal },
  )
  return data.estimates ?? {}
}

/** POST /owners/statements/deliveries: emails every ready statement of the month. */
export function sendReadyStatements(period: string) {
  return api.post<SendMonthRun>('/owners/statements/deliveries', { period: safeMonth(period) })
}

function rangeQuery(range: DayRange) {
  if (!DAY.test(range.start) || !DAY.test(range.end))
    throw new ApiError(400, 'INVALID_PREVIEW_PERIOD', 'Invalid period')
  return { start: range.start, end: range.end }
}

/** GET /owners/{id}/statements/preview: the statement's figures for a period, nothing saved. */
export function previewStatement(ownerId: string, range: DayRange, signal?: AbortSignal) {
  return api.get<StatementPreview>(`/owners/${safeId(ownerId, 'owner')}/statements/preview`, {
    query: rangeQuery(range),
    signal,
  })
}

/** GET /owners/{id}/statements/preview/pdf: the preview as a PDF marked PREVIEW. */
export function previewStatementPdf(
  ownerId: string,
  range: DayRange,
  lang: string,
  signal?: AbortSignal,
) {
  return api.blob(`/owners/${safeId(ownerId, 'owner')}/statements/preview/pdf`, {
    query: { ...rangeQuery(range), lang: lang === 'en' ? 'en' : 'fr' },
    signal,
  })
}

/** POST /owners/{id}/statements: the month's statement for one owner (the review rules apply). */
export function generateOwnerStatement(ownerId: string, range: DayRange) {
  const { start, end } = rangeQuery(range)
  // The end runs to the last second of its day, as the monthly run does.
  return api.post<unknown>(`/owners/${safeId(ownerId, 'owner')}/statements`, {
    period_start: `${start}T00:00:00Z`,
    period_end: `${end}T23:59:59Z`,
    statement_type: 'monthly',
  })
}

/** POST …/open-review: a draft goes to "Needs review". */
export function openStatementReview(ownerId: string, statementId: string) {
  return api.post<unknown>(statementPath(ownerId, statementId, '/open-review'), {})
}

/** POST …/finalize: a statement in review is approved (ready to send). */
export function approveStatement(ownerId: string, statementId: string) {
  return api.post<unknown>(statementPath(ownerId, statementId, '/finalize'), {})
}

/** PATCH …: a ready statement not sent yet goes back to review, with the reason. */
export function returnStatementToReview(ownerId: string, statementId: string, reason: string) {
  return api.patch<unknown>(statementPath(ownerId, statementId), {
    action: 'return_to_review',
    reason,
  })
}

/** POST …/revisions: a sent statement is kept; a corrected revision waits for review. */
export function amendStatement(ownerId: string, statementId: string, reason: string) {
  return api.post<unknown>(statementPath(ownerId, statementId, '/revisions'), { reason })
}

/** POST …/send: emails a ready (or already sent) statement to its owner. */
export function sendStatement(ownerId: string, statementId: string) {
  return api.post<unknown>(statementPath(ownerId, statementId, '/send'), {})
}

/** GET …/pdf: the saved statement's PDF. */
export function statementPdf(ownerId: string, statementId: string, signal?: AbortSignal) {
  return api.blob(statementPath(ownerId, statementId, '/pdf'), {
    query: { inline: 'true' },
    signal,
  })
}

/** GET …/statements/{id}: one statement with its lines and history. */
export function getStatement(ownerId: string, statementId: string, signal?: AbortSignal) {
  return api.get<OwnerStatementDetail>(statementPath(ownerId, statementId), { signal })
}

/** POST …/refresh: a draft or statement in review takes its expenses from the ledger again. */
export function refreshStatement(ownerId: string, statementId: string) {
  return api.post<OwnerStatementDetail>(statementPath(ownerId, statementId, '/refresh'), {})
}

/** POST …/discard: a draft or statement in review is dropped, with the reason. */
export function discardStatement(ownerId: string, statementId: string, reason: string) {
  return api.post<OwnerStatementDetail>(statementPath(ownerId, statementId, '/discard'), {
    reason,
  })
}

/** POST …/mark-sent: a ready statement is recorded as sent without an email (handed over). */
export function markStatementSent(ownerId: string, statementId: string) {
  return api.post<OwnerStatementDetail>(statementPath(ownerId, statementId, '/mark-sent'), {})
}

/** Every active lease at once (a few hundred at most): search, filter and pages are local, as in the old app. */
export const RENTER_LIST_LIMIT = 5000

/** GET /statements?party_type=renter: each active lease with what its renter owes today. */
export async function listRenterStatements(signal?: AbortSignal) {
  const data = await api.get<{ statements?: RenterStatementRow[] | null; total_count?: number }>(
    '/statements',
    { query: { party_type: 'renter', limit: RENTER_LIST_LIMIT, offset: 0 }, signal },
  )
  return data.statements ?? []
}

/** The i18n key of an error from these calls. */
export function statementErrorKey(error: unknown, te: (key: string) => boolean): string {
  if (isApiError(error)) {
    if (error.status === 403) return 'statements.errors.forbidden'
    if (error.code === 'network_error') return 'statements.errors.network'
    const key = `statements.errors.codes.${error.code}`
    if (error.code && te(key)) return key
  }
  return 'statements.errors.generic'
}
