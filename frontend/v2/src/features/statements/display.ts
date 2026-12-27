import { salutationCode } from '@/features/owners/display'
import { formatNumber } from '@/lib/format'
import type {
  DayRange,
  OwnerMonthRow,
  OwnerStatementDetail,
  RenterBucket,
  RenterStatementRow,
  ReviewAction,
  ReviewReason,
  StatementAction,
  StatementBucket,
  StatementStatus,
} from './types'

type Translate = (key: string, named?: Record<string, unknown>, plural?: number) => string

/** This month, YYYY-MM (UTC, like the API's periods). */
export function currentMonth(now = new Date()): string {
  return now.toISOString().slice(0, 7)
}

/** The month `offset` months away from `period` (YYYY-MM). */
export function shiftMonth(period: string, offset: number): string {
  const [y, m] = period.split('-').map(Number) as [number, number]
  const date = new Date(Date.UTC(y, m - 1 + offset, 1))
  return date.toISOString().slice(0, 7)
}

/** The months to choose from, newest first: `count` months up to `latest`. */
export function recentMonths(latest: string, count = 24): string[] {
  return Array.from({ length: count }, (_, i) => shiftMonth(latest, -i))
}

/** The calendar month YYYY-MM as inclusive days. */
export function monthRange(period: string): DayRange {
  const [y, m] = period.split('-').map(Number) as [number, number]
  const last = new Date(Date.UTC(y, m, 0)).getUTCDate()
  const month = String(m).padStart(2, '0')
  return { start: `${y}-${month}-01`, end: `${y}-${month}-${String(last).padStart(2, '0')}` }
}

/** Whether `value` is a month the page can show: YYYY-MM, not after this month. */
export function isPickableMonth(value: unknown, latest = currentMonth()): value is string {
  return typeof value === 'string' && /^\d{4}-(0[1-9]|1[0-2])$/.test(value) && value <= latest
}

/** Where a row stands: older viewed and paid statements were delivered, so they count as sent. */
export function bucketOf(row: Pick<OwnerMonthRow, 'statement'>): StatementBucket {
  const status = row.statement?.status
  if (!status) return 'none'
  if (status === 'finalized') return 'ready'
  if (status === 'sent' || status === 'viewed' || status === 'paid') return 'sent'
  return 'review'
}

/** The badge colour of a status (none: not generated yet). */
export function statusVariant(status: StatementStatus | 'none') {
  switch (status) {
    case 'none':
      return 'muted' as const
    case 'finalized':
      return 'info' as const
    case 'sent':
    case 'viewed':
    case 'paid':
      return 'success' as const
    case 'reopened':
      return 'violet' as const
    case 'discarded':
    case 'superseded':
      return 'muted' as const
    default:
      return 'warning' as const // draft, pending_review
  }
}

const KNOWN_STATUSES = [
  'draft',
  'pending_review',
  'reopened',
  'finalized',
  'sent',
  'viewed',
  'paid',
  'discarded',
  'superseded',
]

/** The words of a status; an unknown one is shown as it is. */
export function statusLabel(t: Translate, status: StatementStatus | 'none'): string {
  if (status === 'none') return t('statements.status.none')
  return KNOWN_STATUSES.includes(status) ? t(`statements.status.${status}`) : status
}

/** One reason a statement waits for review, in words. */
export function reviewReasonText(t: Translate, reason: ReviewReason, locale: string): string {
  switch (reason.code) {
    case 'net_change': {
      const percent = reason.percent ?? 0
      const sign = percent > 0 ? '+' : ''
      return t('statements.reasons.net_change', {
        percent: `${sign}${formatNumber(Math.round(percent), locale)}`,
      })
    }
    case 'held_lines':
    case 'advance_or_adjustment':
      return t(`statements.reasons.${reason.code}`, { count: reason.count ?? 0 }, reason.count ?? 0)
    case 'amendment':
      return t('statements.reasons.amendment', {
        replaces: reason.replaces || '—',
        note: reason.note || '—',
      })
    case 'owner_owes_agency':
    case 'no_rent':
    case 'review_all':
      return t(`statements.reasons.${reason.code}`)
    default:
      return t('statements.reasons.other')
  }
}

/** "Mr Kouassi Yao": the owner with their title when a person. */
export function ownerName(t: Translate, row: Pick<OwnerMonthRow, 'owner_name' | 'salutation'>) {
  const name = row.owner_name?.trim() || t('statements.unnamedOwner')
  const code = salutationCode(row.salutation)
  return code && row.owner_name?.trim() ? `${t(`owners.salutations.${code}`)} ${name}` : name
}

/**
 * The actions of a row, the main one first. Approving needs the statement in
 * review (a draft is opened for review first); sending needs an email address.
 */
export function rowActions(row: OwnerMonthRow): StatementAction[] {
  const status = row.statement?.status
  if (!status) return ['generate', 'preview']
  switch (status) {
    case 'draft':
      return ['openReview', 'review', 'pdf']
    case 'pending_review':
      return ['approve', 'review', 'pdf']
    case 'finalized':
      return row.has_email
        ? ['send', 'review', 'pdf', 'backToReview']
        : ['review', 'pdf', 'backToReview']
    case 'sent':
    case 'viewed':
    case 'paid':
      return row.has_email ? ['review', 'pdf', 'send', 'amend'] : ['review', 'pdf', 'amend']
    default:
      return ['review', 'pdf'] // reopened: corrected on the review page
  }
}

/**
 * The actions of the review page, the main one first. Only a draft or a
 * statement in review can be refreshed or discarded (the backend's rule); a
 * ready one can be emailed, or recorded as handed over without an email.
 */
export function reviewActions(
  statement: Pick<OwnerStatementDetail, 'status' | 'owner_email'>,
): ReviewAction[] {
  const email = !!statement.owner_email?.trim()
  switch (statement.status) {
    case 'draft':
      return ['openReview', 'refresh', 'pdf', 'discard']
    case 'pending_review':
      return ['approve', 'refresh', 'pdf', 'discard']
    case 'finalized':
      return email
        ? ['send', 'markSent', 'pdf', 'backToReview']
        : ['markSent', 'pdf', 'backToReview']
    case 'sent':
    case 'viewed':
    case 'paid':
      return email ? ['amend', 'send', 'pdf'] : ['amend', 'pdf']
    case 'discarded':
    case 'superseded':
      return []
    default:
      return ['pdf']
  }
}

/** What the rent lines add up to, to check against the statement's saved total. */
export function rentLinesTotal(statement: Pick<OwnerStatementDetail, 'rental_incomes'>): number {
  return (statement.rental_incomes ?? []).reduce(
    (sum, l) => sum + (l.rent_received?.amount ?? 0),
    0,
  )
}

/** Owes or up to date: a renter with nothing (or a credit) left to pay is up to date. */
export function renterBucketOf(row: Pick<RenterStatementRow, 'amount_due'>): RenterBucket {
  return row.amount_due > 0 ? 'owes' : 'upToDate'
}

/** "Mrs Fatou Camara": the renter with their title when a person. */
export function renterName(
  t: Translate,
  te: (key: string) => boolean,
  row: Pick<RenterStatementRow, 'party_name' | 'salutation'>,
): string {
  const name = row.party_name?.trim()
  if (!name) return t('statements.renters.unnamed')
  const code = row.salutation?.trim().toLowerCase()
  const key = `renters.salutations.${code}`
  return code && te(key) ? `${t(key)} ${name}` : name
}
