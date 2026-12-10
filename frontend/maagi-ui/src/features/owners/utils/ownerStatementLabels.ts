import type { ReviewReason, OwnerStatementStatus } from '@/services/ownerStatementsService'
import { MAAGIApiError } from '@/services/apiClient'

type Translate = (key: string, params?: Record<string, unknown>) => string

/** The status a row shows: the statement's, or "none" when there is no statement yet. */
export type StatementDisplayStatus = OwnerStatementStatus | 'none'

/** Badge colours per status: grey none/draft, amber review, blue ready, green sent. */
export function statementBadgeClass(status: StatementDisplayStatus): string {
  switch (status) {
    case 'pending_review':
    case 'reopened':
      return 'bg-amber-100 text-amber-800'
    case 'finalized':
      return 'bg-blue-100 text-blue-800'
    case 'sent':
      return 'bg-green-100 text-green-800'
    default:
      return 'bg-gray-100 text-gray-700'
  }
}

export function statementStatusLabel(t: Translate, status: StatementDisplayStatus): string {
  const key = `ownerStatements.status.${status}`
  const label = t(key)
  return label === key ? String(status) : label
}

/** One line per review reason, e.g. "Net due −41% vs last month". */
export function reviewReasonLabel(t: Translate, reason: ReviewReason): string {
  if (reason.code === 'net_change' && typeof reason.percent === 'number') {
    const sign = reason.percent > 0 ? '+' : reason.percent < 0 ? '−' : ''
    return t('ownerStatements.reasons.net_change', { percent: `${sign}${Math.abs(reason.percent)}` })
  }
  if (reason.code === 'amendment') {
    return t('ownerStatements.reasons.amendment', { replaces: reason.replaces ?? '', note: reason.note ?? '' })
  }
  return t(`ownerStatements.reasons.${reason.code}`)
}

/** A backend error code localized, else the generic action error. */
export function statementErrorMessage(t: Translate, err: unknown): string {
  const code = err instanceof MAAGIApiError ? err.code : undefined
  if (code) {
    const key = `ownerStatements.errors.${code}`
    const msg = t(key)
    if (msg !== key) return msg
  }
  return t('ownerStatements.month.actionError')
}
