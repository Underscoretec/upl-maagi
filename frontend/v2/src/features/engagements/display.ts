import type { BadgeVariants } from '@/components/ui/badge'
import { formatDate, formatMoney, formatNumber } from '@/lib/format'
import { currencyDigits } from '@/features/properties/create/units'
import type { ApiEngagement, EngagementStatus } from './types'

/** PLACEHOLDER: the agency's currency is not in the API yet (CI → XOF), as for properties. */
export { DEFAULT_CURRENCY } from '@/features/properties/create/units'

type Translate = (key: string, params?: Record<string, unknown>) => string

// --- Calendar days -------------------------------------------------------------
// Engagement dates are days. The API sends and takes them as timestamps at
// midnight UTC; the screens work with YYYY-MM-DD and compare them as text.

/** "2026-03-01T00:00:00Z" → "2026-03-01"; '' when there is none. */
export const toDay = (value?: string | null) => (value ? value.slice(0, 10) : '')

/** "2026-03-01" → "2026-03-01T00:00:00Z", what the API's Go time.Time fields accept. */
export const toTimestamp = (day: string) => `${day}T00:00:00Z`

/** Today in UTC, the calendar the backend uses. */
export const todayUtc = (now = new Date()) => now.toISOString().slice(0, 10)

/** The day before a day: the last day of the engagement a handover replaces. */
export function dayBefore(day: string): string {
  const date = new Date(toTimestamp(day))
  date.setUTCDate(date.getUTCDate() - 1)
  return date.toISOString().slice(0, 10)
}

/** "Mar 1, 2026 – Feb 28, 2027", "Mar 1, 2026 – Open-ended". */
export function engagementPeriod(e: ApiEngagement, t: Translate, locale: string): string {
  const start = e.start_date ? formatDate(e.start_date, locale) : t('engagements.period.noStart')
  const end = e.end_date ? formatDate(e.end_date, locale) : t('engagements.period.openEnded')
  return `${start} – ${end}`
}

// --- Labels and colours --------------------------------------------------------

const STATUS_VARIANT: Record<string, BadgeVariants['variant']> = {
  active: 'success',
  scheduled: 'info',
  paused: 'warning',
  draft: 'muted',
  closed: 'muted',
}
export const statusVariant = (status: string) => STATUS_VARIANT[status] ?? 'muted'

const TYPE_VARIANT: Record<string, BadgeVariants['variant']> = {
  rental: 'success',
  sales: 'info',
  tax: 'violet',
}
export const typeVariant = (type: string) => TYPE_VARIANT[type] ?? 'muted'

/** A known value's label, or the raw value for one the app does not know yet. */
export function enumLabel(
  t: Translate,
  te: (key: string) => boolean,
  group: 'types' | 'statuses',
  value: string,
) {
  const key = `engagements.${group}.${value}`
  return te(key) ? t(key) : value
}

/** "ENG-0012", or the id's end for an engagement without a reference. */
export const engagementReference = (e: Pick<ApiEngagement, 'reference' | 'id'>) =>
  e.reference || `#${e.id.slice(-8).toUpperCase()}`

/** "Riviera 3, Abidjan": where the property is, without repeats. */
export function engagementLocation(e: ApiEngagement): string {
  const parts = [e.property_neighborhood, e.property_district, e.property_city]
    .map((part) => part?.trim())
    .filter((part): part is string => !!part)
  return [...new Set(parts)].join(', ')
}

// --- What can be done -----------------------------------------------------------

export type EngagementActionId = 'activate' | 'unschedule' | 'pause' | 'close'

/**
 * The status changes the backend allows from a status (CanTransitionTo in
 * engagement_status.go): activate from draft or paused (it schedules when the
 * start date is still to come), unschedule a scheduled one, pause an active
 * one, close any but a closed one.
 */
export function allowedActions(status: EngagementStatus | string): EngagementActionId[] {
  switch (status) {
    case 'draft':
      return ['activate', 'close']
    case 'scheduled':
      return ['unschedule', 'close']
    case 'active':
      return ['pause', 'close']
    case 'paused':
      return ['activate', 'close']
    default:
      return []
  }
}

/** Activating with a start date still to come schedules it instead. */
export const startsLater = (e: Pick<ApiEngagement, 'start_date'>, today = todayUtc()) =>
  toDay(e.start_date) > today

/** A closed engagement can no longer change. */
export const isEditable = (e: Pick<ApiEngagement, 'status'>) => e.status !== 'closed'

// --- Commission in words ----------------------------------------------------------

/** An amount in major units (as engagements carry them) in the reader's format. */
export function formatMajor(amount: number, currency: string, locale: string): string {
  return formatMoney(
    { amount: Math.round(amount * 10 ** currencyDigits(currency)), currency },
    locale,
  )
}

const SERVICES = new Set(['rental', 'sales', 'tax'])

/**
 * "8% of rent collected", "50,000 F CFA per year", "8% up to 500,000 F CFA,
 * 6% up to 1,000,000 F CFA, then 5%".
 */
export function commissionSummary(
  e: Pick<
    ApiEngagement,
    | 'engagement_type'
    | 'commission_type'
    | 'commission_rate'
    | 'commission_amount'
    | 'commission_tiers'
    | 'commission_tier_mode'
  >,
  t: Translate,
  locale: string,
  currency: string,
): string {
  const service = SERVICES.has(e.engagement_type) ? e.engagement_type : 'rental'
  const rate = (value: number) => formatNumber(value, locale)
  const money = (value: number) => formatMajor(value, currency, locale)
  const s = 'engagements.commission.summary'

  if (e.commission_type === 'fixed') {
    return t(`${s}.fixed.${service}`, { amount: money(e.commission_amount ?? 0) })
  }
  if (e.commission_type === 'tiered') {
    const tiers = e.commission_tiers ?? []
    const first = tiers[0]
    if (!first) return t(`${s}.notSet`)
    const text =
      tiers.length === 1
        ? t(`${s}.tieredAll`, { rate: rate(first.rate) })
        : tiers
            .map((tier, i) =>
              tier.up_to === null || i === tiers.length - 1
                ? t(`${s}.tieredThen`, { rate: rate(tier.rate) })
                : t(`${s}.tieredUpTo`, { rate: rate(tier.rate), limit: money(tier.up_to) }),
            )
            .join(', ')
    return e.commission_tier_mode === 'progressive' ? `${text} ${t(`${s}.progressive`)}` : text
  }
  // percent, or no type (percent is the default)
  if (e.commission_rate === null || e.commission_rate === undefined) return t(`${s}.notSet`)
  return t(`${s}.percent.${service}`, { rate: rate(e.commission_rate) })
}
