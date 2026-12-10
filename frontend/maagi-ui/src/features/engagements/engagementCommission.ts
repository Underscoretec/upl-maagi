/**
 * Pure helpers for engagement commissions and the activation handover.
 * No Vue / store dependencies so they can be unit-tested directly.
 *
 * Money is in major units (the backend never uses minor units for engagements).
 */
import type {
  CommissionTerms,
  CommissionTier,
  CommissionTierMode,
  CommissionType,
  Engagement,
  EngagementType
} from '@/types/engagement'
import { fromMinorUnits, getDefaultCurrency } from '@/utils/currency'

export type TranslateFn = (key: string, params?: Record<string, unknown>) => string
export type AmountFormatter = (amount: number) => string

// ---------------------------------------------------------------------------
// Dates (calendar days as YYYY-MM-DD, compared as strings)
// ---------------------------------------------------------------------------

/** First 10 chars of an ISO date/time, or '' when empty. */
export function toDay(value?: string | null): string {
  return value ? value.slice(0, 10) : ''
}

/** The calendar day before `day` (YYYY-MM-DD), computed in UTC so DST never shifts it. */
export function dayBefore(day: string): string {
  const d = new Date(`${day}T00:00:00Z`)
  d.setUTCDate(d.getUTCDate() - 1)
  return d.toISOString().slice(0, 10)
}

// ---------------------------------------------------------------------------
// Commission summary in words
// ---------------------------------------------------------------------------

function rateText(rate: number): string {
  return String(Number(rate.toFixed(4)))
}

/** The commission types offered for a service. Tax only offers a fixed yearly fee. */
export function allowedCommissionTypes(type: EngagementType): CommissionType[] {
  return type === 'tax' ? ['fixed'] : ['percent', 'fixed', 'tiered']
}

/** "8% of rent collected", "75 000 FCFA / year", "8% up to 500 000 FCFA, then 5%"... */
export function summarizeCommission(
  e: CommissionTerms & { engagement_type: EngagementType },
  t: TranslateFn,
  fmt: AmountFormatter
): string {
  const service = e.engagement_type
  const kind = e.commission_type ?? 'percent'

  if (kind === 'fixed') {
    return t(`engagements.commission.summary.fixed.${service}`, { amount: fmt(e.commission_amount ?? 0) })
  }

  if (kind === 'tiered') {
    const tiers = e.commission_tiers ?? []
    if (tiers.length === 0) return t('engagements.commission.summary.notSet')
    let text: string
    if (tiers.length === 1) {
      text = t('engagements.commission.summary.tieredSingle', { rate: rateText(tiers[0].rate) })
    } else {
      const parts: string[] = []
      tiers.forEach((tier, i) => {
        const last = i === tiers.length - 1
        if (last || tier.up_to == null) {
          parts.push(t('engagements.commission.summary.tieredThen', { rate: rateText(tier.rate) }))
        } else {
          parts.push(
            t(i === 0 ? 'engagements.commission.summary.tieredFirst' : 'engagements.commission.summary.tieredNext', {
              rate: rateText(tier.rate),
              limit: fmt(tier.up_to)
            })
          )
        }
      })
      text = parts.join(', ')
    }
    if (e.commission_tier_mode === 'progressive') {
      text += ` ${t('engagements.commission.summary.progressiveSuffix')}`
    }
    return text
  }

  // percent
  if (service === 'tax' && e.commission_rate == null) return t('engagements.commission.summary.percentTaxNoRate')
  if (e.commission_rate == null) return t('engagements.commission.summary.notSet')
  return t(`engagements.commission.summary.percent.${service}`, { rate: rateText(e.commission_rate) })
}

// ---------------------------------------------------------------------------
// Tier labels and validation
// ---------------------------------------------------------------------------

/** Labels for the tier rows ("First 500 000 FCFA", "Above 500 000 FCFA"), generated from the limits. */
export function tierLabels(tiers: CommissionTier[], fmt: AmountFormatter, t: TranslateFn): string[] {
  return tiers.map((tier, i) => {
    const last = i === tiers.length - 1
    const prev = i > 0 ? tiers[i - 1].up_to : null
    if (last || tier.up_to == null) {
      if (i === 0) return t('engagements.commission.tierLabel.all')
      return t('engagements.commission.tierLabel.above', { limit: prev != null ? fmt(prev) : '…' })
    }
    if (i === 0) return t('engagements.commission.tierLabel.first', { limit: fmt(tier.up_to) })
    return t('engagements.commission.tierLabel.between', {
      from: prev != null ? fmt(prev) : '…',
      to: fmt(tier.up_to)
    })
  })
}

export type CommissionErrorCode =
  | 'ENGAGEMENT_COMMISSION_TYPE_INVALID'
  | 'ENGAGEMENT_COMMISSION_RATE_INVALID'
  | 'ENGAGEMENT_COMMISSION_AMOUNT_INVALID'
  | 'ENGAGEMENT_COMMISSION_TIERS_REQUIRED'
  | 'ENGAGEMENT_COMMISSION_TIERS_NOT_ASCENDING'
  | 'ENGAGEMENT_COMMISSION_TIER_OPEN_NOT_LAST'
  | 'ENGAGEMENT_COMMISSION_TIER_OPEN_REQUIRED'
  | 'ENGAGEMENT_COMMISSION_TIER_RATE_INVALID'
  | 'ENGAGEMENT_COMMISSION_TIER_MODE_INVALID'

function validRate(rate: unknown): boolean {
  return typeof rate === 'number' && Number.isFinite(rate) && rate >= 0 && rate <= 100
}

/** Mirrors the backend tier rules. Returns the error codes (empty = valid). */
export function validateTiers(tiers: CommissionTier[] | null | undefined): CommissionErrorCode[] {
  const codes = new Set<CommissionErrorCode>()
  if (!tiers || tiers.length === 0) return ['ENGAGEMENT_COMMISSION_TIERS_REQUIRED']

  let prev = 0
  tiers.forEach((tier, i) => {
    const last = i === tiers.length - 1
    if (!validRate(tier.rate)) codes.add('ENGAGEMENT_COMMISSION_TIER_RATE_INVALID')
    if (tier.up_to == null) {
      if (!last) codes.add('ENGAGEMENT_COMMISSION_TIER_OPEN_NOT_LAST')
      return
    }
    if (last) codes.add('ENGAGEMENT_COMMISSION_TIER_OPEN_REQUIRED')
    if (!Number.isFinite(tier.up_to) || tier.up_to <= prev) {
      codes.add('ENGAGEMENT_COMMISSION_TIERS_NOT_ASCENDING')
    } else {
      prev = tier.up_to
    }
  })
  return [...codes]
}

/** Mirrors the backend commission rules for the chosen type. Returns the error codes (empty = valid). */
export function validateCommission(terms: CommissionTerms, service: EngagementType): CommissionErrorCode[] {
  const kind = terms.commission_type
  if (kind !== 'percent' && kind !== 'fixed' && kind !== 'tiered') return ['ENGAGEMENT_COMMISSION_TYPE_INVALID']
  if (service === 'tax' && kind === 'tiered') return ['ENGAGEMENT_COMMISSION_TYPE_INVALID']
  if (kind === 'percent') {
    return validRate(terms.commission_rate) ? [] : ['ENGAGEMENT_COMMISSION_RATE_INVALID']
  }
  if (kind === 'fixed') {
    const a = terms.commission_amount
    return typeof a === 'number' && Number.isFinite(a) && a >= 0 ? [] : ['ENGAGEMENT_COMMISSION_AMOUNT_INVALID']
  }
  const codes = validateTiers(terms.commission_tiers)
  const mode = terms.commission_tier_mode
  if (mode !== undefined && mode !== 'flat_by_band' && mode !== 'progressive') {
    codes.push('ENGAGEMENT_COMMISSION_TIER_MODE_INVALID')
  }
  return codes
}

// ---------------------------------------------------------------------------
// Worked example
// ---------------------------------------------------------------------------

function round2(n: number): number {
  return Math.round(n * 100) / 100
}

/** Commission earned on `base` (a monthly rent, a sale price) under the given terms. */
export function computeCommission(terms: CommissionTerms, base: number): number {
  if (!Number.isFinite(base) || base < 0) return 0
  const kind = terms.commission_type ?? 'percent'
  if (kind === 'fixed') return round2(terms.commission_amount ?? 0)
  if (kind === 'percent') return round2((base * (terms.commission_rate ?? 0)) / 100)

  const tiers = terms.commission_tiers ?? []
  const mode: CommissionTierMode = terms.commission_tier_mode ?? 'flat_by_band'
  if (tiers.length === 0) return 0

  if (mode === 'progressive') {
    let total = 0
    let lower = 0
    for (const tier of tiers) {
      const upper = tier.up_to ?? Infinity
      const slice = Math.max(0, Math.min(base, upper) - lower)
      total += (slice * tier.rate) / 100
      if (tier.up_to == null || base <= upper) break
      lower = upper
    }
    return round2(total)
  }

  // flat_by_band: the band the amount falls in applies to the whole amount
  const band = tiers.find(tier => tier.up_to == null || base <= tier.up_to) ?? tiers[tiers.length - 1]
  return round2((base * band.rate) / 100)
}

/** Default sample amount: the average of the property's active lease rents (rental), else 750 000. */
export function defaultSampleAmount(service: EngagementType, leaseRents: number[]): number {
  if (service === 'rental' && leaseRents.length > 0) {
    const avg = leaseRents.reduce((s, r) => s + r, 0) / leaseRents.length
    if (avg > 0) return Math.round(avg)
  }
  return 750000
}

// ---------------------------------------------------------------------------
// Activation / handover
// ---------------------------------------------------------------------------

export type ActivationKind =
  /** Nothing else is active for the service: activate now. */
  | 'activate'
  /** Start date in the future, nothing active: becomes scheduled. */
  | 'schedule'
  /** Start date in the future while another is active: scheduled; handover on the start date. */
  | 'schedule_handover'
  /** Start today or earlier while another is active: ask before replacing it now. */
  | 'replace_confirm'

export interface ActivationDecision {
  kind: ActivationKind
  /** The active engagement that would be replaced (handover kinds only). */
  replaces?: Engagement
  /** The day the replaced engagement ends (the day before the start). */
  endsOn?: string
  startDay: string
}

/** True when the activation lands in the future, so the engagement becomes "scheduled". */
export function isScheduling(kind: ActivationKind): boolean {
  return kind === 'schedule' || kind === 'schedule_handover'
}

/**
 * Decide what activating an engagement does. `siblings` are the other engagements of the
 * property (any service, may include the engagement itself - it is ignored).
 */
export function decideActivation(input: {
  id?: string
  engagementType: EngagementType
  startDate: string
  today: string
  siblings: Engagement[]
}): ActivationDecision {
  const startDay = toDay(input.startDate) || input.today
  const replaces = input.siblings.find(
    e => e.id !== input.id && e.engagement_type === input.engagementType && e.status === 'active'
  )
  const future = startDay > input.today
  if (future) {
    return replaces
      ? { kind: 'schedule_handover', replaces, endsOn: dayBefore(startDay), startDay }
      : { kind: 'schedule', startDay }
  }
  return replaces
    ? { kind: 'replace_confirm', replaces, endsOn: dayBefore(startDay), startDay }
    : { kind: 'activate', startDay }
}

// ---------------------------------------------------------------------------
// Error mapping (never show codes or backend messages)
// ---------------------------------------------------------------------------

const KNOWN_ERROR_CODES = new Set<string>([
  'ENGAGEMENT_ALREADY_ACTIVE',
  'ENGAGEMENT_ALREADY_SCHEDULED',
  'ENGAGEMENT_NOT_FOUND',
  'ENGAGEMENT_NOT_SCHEDULED',
  'ENGAGEMENT_START_DATE_REQUIRED',
  'ENGAGEMENT_CANNOT_ACTIVATE',
  'ENGAGEMENT_CANNOT_SCHEDULE',
  'ENGAGEMENT_CANNOT_PAUSE',
  'ENGAGEMENT_CANNOT_CLOSE',
  'ENGAGEMENT_END_BEFORE_START',
  'ENGAGEMENT_CLOSE_DATE_IN_FUTURE',
  'ENGAGEMENT_END_DATE_INVALID',
  'ENGAGEMENT_COMMISSION_TYPE_INVALID',
  'ENGAGEMENT_COMMISSION_RATE_INVALID',
  'ENGAGEMENT_COMMISSION_AMOUNT_INVALID',
  'ENGAGEMENT_COMMISSION_TIERS_REQUIRED',
  'ENGAGEMENT_COMMISSION_TIERS_NOT_ASCENDING',
  'ENGAGEMENT_COMMISSION_TIER_OPEN_NOT_LAST',
  'ENGAGEMENT_COMMISSION_TIER_OPEN_REQUIRED',
  'ENGAGEMENT_COMMISSION_TIER_RATE_INVALID',
  'ENGAGEMENT_COMMISSION_TIER_MODE_INVALID'
])

/** The backend error code of a thrown error (MAAGIApiError or raw axios), if any. */
export function engagementErrorCode(err: unknown): string | undefined {
  const e = err as { code?: unknown; response?: { data?: { code?: unknown } } } | null | undefined
  const code = e?.code ?? e?.response?.data?.code
  return typeof code === 'string' ? code : undefined
}

/** i18n key of the sentence for an error code; unknown codes get the generic sentence. */
export function engagementErrorKey(code: string | undefined | null): string {
  if (code && KNOWN_ERROR_CODES.has(code)) return `engagements.apiErrors.${code.toLowerCase()}`
  return 'engagements.apiErrors.generic'
}

/** Translated sentence for a thrown error. Never exposes codes, SQL or backend messages. */
export function engagementErrorMessage(err: unknown, t: TranslateFn): string {
  return t(engagementErrorKey(engagementErrorCode(err)))
}

// ---------------------------------------------------------------------------
// Form state <-> API terms
// ---------------------------------------------------------------------------

export interface TierRow {
  up_to: number | null
  rate: number | null
}

/** Editable commission state of the engagement form (numbers are null while empty). */
export interface CommissionFormState {
  type: CommissionType
  rate: number | null
  amount: number | null
  tiers: TierRow[]
  mode: CommissionTierMode
}

function num(v: unknown): number | null {
  if (v === '' || v === null || v === undefined) return null
  const n = typeof v === 'number' ? v : Number(v)
  return Number.isFinite(n) ? n : null
}

export function emptyCommissionForm(service: EngagementType = 'rental'): CommissionFormState {
  return {
    type: service === 'tax' ? 'fixed' : 'percent',
    rate: null,
    amount: null,
    tiers: [
      { up_to: null, rate: null },
      { up_to: null, rate: null }
    ],
    mode: 'flat_by_band'
  }
}

export function commissionFormFromEngagement(e: Engagement): CommissionFormState {
  const base = emptyCommissionForm(e.engagement_type)
  const tiers = (e.commission_tiers ?? []).map(t => ({ up_to: t.up_to ?? null, rate: t.rate }))
  return {
    type: e.commission_type ?? 'percent',
    rate: e.commission_rate ?? null,
    amount: e.commission_amount ?? null,
    tiers: tiers.length >= 2 ? tiers : tiers.length === 1 ? [{ up_to: null, rate: null }, tiers[0]] : base.tiers,
    mode: e.commission_tier_mode ?? 'flat_by_band'
  }
}

/** The API payload of the form: only the fields of the chosen type. The last tier is always open-ended. */
export function commissionTermsFromForm(form: CommissionFormState): CommissionTerms {
  if (form.type === 'fixed') {
    return { commission_type: 'fixed', commission_amount: num(form.amount) ?? undefined }
  }
  if (form.type === 'tiered') {
    const last = form.tiers.length - 1
    return {
      commission_type: 'tiered',
      commission_tier_mode: form.mode,
      commission_tiers: form.tiers.map((row, i) => ({
        up_to: i === last ? null : num(row.up_to),
        rate: num(row.rate) as number
      }))
    }
  }
  return { commission_type: 'percent', commission_rate: num(form.rate) ?? undefined }
}

// ---------------------------------------------------------------------------
// Commission rule history (rules store minor units; engagements use major units)
// ---------------------------------------------------------------------------

export interface RuleLike {
  calcType: string
  ratePercent?: number
  amount?: { amount: number; currency: string }
  tiers?: { upTo: number | null; ratePercent: number }[]
  tierMode?: string
}

/** Terms of a commission rule in major units, so the same summary/maths apply. */
export function termsFromRule(rule: RuleLike): CommissionTerms {
  if (rule.calcType === 'fixed') {
    return {
      commission_type: 'fixed',
      commission_amount: rule.amount ? fromMinorUnits(rule.amount.amount, rule.amount.currency) : 0
    }
  }
  if (rule.calcType === 'tiered') {
    const cur = getDefaultCurrency()
    return {
      commission_type: 'tiered',
      commission_tier_mode: rule.tierMode === 'progressive' ? 'progressive' : 'flat_by_band',
      commission_tiers: (rule.tiers ?? []).map(t => ({
        up_to: t.upTo == null ? null : fromMinorUnits(t.upTo, cur),
        rate: t.ratePercent
      }))
    }
  }
  return { commission_type: 'percent', commission_rate: rule.ratePercent }
}

// ---------------------------------------------------------------------------
// Tax: yearly fee prorated to the days covered
// ---------------------------------------------------------------------------

export interface YearlyFee {
  amount: number
  /** Days of the year covered (inclusive). */
  days: number
  daysInYear: number
  from: string
  to: string
  /** The day the fee is charged: the later of 1 January and the start date. */
  chargedOn: string
}

function isLeap(y: number): boolean {
  return (y % 4 === 0 && y % 100 !== 0) || y % 400 === 0
}

function daysBetweenInclusive(from: string, to: string): number {
  const a = Date.parse(`${from}T00:00:00Z`)
  const b = Date.parse(`${to}T00:00:00Z`)
  return Math.max(0, Math.round((b - a) / 86400000) + 1)
}

/** This year's fee: the yearly amount x days covered / days in the year (366 in leap years). */
export function computeYearlyFee(input: {
  amount: number
  startDate?: string | null
  endDate?: string | null
  today: string
}): YearlyFee {
  const year = Number(input.today.slice(0, 4))
  const jan1 = `${year}-01-01`
  const dec31 = `${year}-12-31`
  const start = toDay(input.startDate)
  const end = toDay(input.endDate)
  const from = start && start > jan1 ? start : jan1
  const to = end && end < dec31 ? end : dec31
  const daysInYear = isLeap(year) ? 366 : 365
  const days = from > to ? 0 : daysBetweenInclusive(from, to)
  return {
    amount: round2((input.amount * days) / daysInYear),
    days,
    daysInYear,
    from,
    to,
    chargedOn: from
  }
}

// ---------------------------------------------------------------------------
// Leases under a rental mandate
// ---------------------------------------------------------------------------

export interface LeaseEstimate {
  count: number
  totalRent: number
  /** Leases counted in the estimate (those with their own rate are excluded). */
  counted: number
  monthlyCommission: number
}

export function estimateLeases(
  terms: CommissionTerms,
  leases: { id: string; rent: number }[],
  ownRateIds: ReadonlySet<string>
): LeaseEstimate {
  const counted = leases.filter(l => !ownRateIds.has(l.id))
  return {
    count: leases.length,
    totalRent: leases.reduce((s, l) => s + l.rent, 0),
    counted: counted.length,
    monthlyCommission: round2(counted.reduce((s, l) => s + computeCommission(terms, l.rent), 0))
  }
}
