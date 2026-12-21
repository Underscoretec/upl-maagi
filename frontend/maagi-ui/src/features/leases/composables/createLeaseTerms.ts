/**
 * Pure helpers for the consolidated create-lease form: form state, duration/end-date math,
 * the first-invoice preview parameters and the CreateLeaseRequest payload. No Vue or network
 * imports so every function is unit-testable on its own.
 *
 * Money: amounts in the form are whole currency units (as the user types them); conversion to
 * the backend's minor units always goes through toMinorUnits (never a hardcoded multiplier).
 */
import type {
  CreateLeaseRequest,
  DepositCustody,
  LeaseTerms,
  RentalFee,
  RentalFees,
} from '@/types/lease'
import type { FirstInvoiceCustomLine } from '@/services/configApi'
import type { BillingBasis, PaymentFrequency } from '@/services/leaseDefaultsApi'
import { toMinorUnits } from '@/utils/currency'

export type CreateLeaseMode = 'prospect' | 'direct'
export type CreateLeaseType = 'residential' | 'commercial'
export type RegulatoryTrack = 'enregistrement' | 'legalisation'
export type DurationChoice = 12 | 24 | 36 | 'custom'
export type CommissionType = 'percent' | 'fixed'
export type FeeKind = 'fee' | 'discount'
export type FeeRecurrence = 'one_time' | 'recurring'

/** Legalization is only available for residential leases below this monthly rent. */
export const LEGALIZATION_RENT_CAP = 500000
/** Fee codes the backend composes from per-lease inputs. */
export const STAMP_DUTY_CODE = 'stamp_duty'
export const KEY_MONEY_CODE = 'key_money'
/** Fee code of the monthly service charges (charges locatives), billed x advance months on the first invoice. */
export const RECURRING_FEES_CODE = 'recurring_fees'
/** Name of the recurring fee row that carries the charges on a direct lease. */
export const SERVICE_CHARGES_NAME = 'Charges locatives'
export const DEFAULT_STAMP_PAGES = 15

/** multiple = "x rent", percent = "% of rent", amount = a flat amount (whole currency units). */
export type FeeRowMode = 'multiple' | 'percent' | 'amount'

/** A catalog fee whose amount the agent edited; sent as fee_amounts[code]. */
export interface FeeOverride {
  mode: FeeRowMode
  /** Factor in the row's own unit (a flat amount for 'amount'). */
  value: number
}

const round2 = (n: number) => Math.round(n * 100) / 100

/** Amount of a factor for a monthly rent, in whole currency units. */
export function factorToAmount(mode: FeeRowMode, factor: number, rent: number): number {
  const f = Number(factor) || 0
  const r = Number(rent) || 0
  if (mode === 'amount') return round2(f)
  return round2(mode === 'multiple' ? r * f : (r * f) / 100)
}

/** Inverse of factorToAmount (0 when the rent is unknown). */
export function amountToFactor(mode: FeeRowMode, amount: number, rent: number): number {
  const a = Number(amount) || 0
  if (mode === 'amount') return a
  const r = Number(rent) || 0
  if (!(r > 0)) return 0
  return round2(mode === 'multiple' ? a / r : (a / r) * 100)
}

/** Amount (whole currency units) of an override for the current rent. */
export function overrideAmount(o: FeeOverride, rent: number): number {
  return factorToAmount(o.mode, o.value, rent)
}

/** Max advance-rent months the form accepts (0 = waived). */
export const MAX_ADVANCE_MONTHS = 12

export interface FeeRow {
  id: string
  label: string
  amount: number
  kind: FeeKind
  recurrence: FeeRecurrence
}

export interface CreateLeaseFormState {
  type: CreateLeaseType
  startDate: string
  durationChoice: DurationChoice
  /** Used (and editable) only when durationChoice is 'custom'. */
  customEndDate: string
  basis: BillingBasis
  frequency: PaymentFrequency
  dueDay: number
  rent: number
  depositMonths: number
  depositCustody: DepositCustody
  /** The renter withholds the owner's tax from the rent (country rule permitting), from withholdingFrom. */
  withholds: boolean
  /** YYYY-MM-DD; empty = from the lease start. */
  withholdingFrom: string
  advanceMonths: number
  commissionType: CommissionType
  commissionValue: number
  track: RegulatoryTrack
  stampPages: number
  keyMoney: number
  /** Monthly service charges (charges locatives), whole currency units; 0 = none. */
  chargesPerMonth: number
  /** Grace days before a payment is late; null until the tenant default is loaded. */
  graceDays: number | null
  /** Edited catalog fees (agency fee, application fee...) by fee code. */
  feeOverrides: Record<string, FeeOverride>
  fees: FeeRow[]
}

// ─── Dates (YYYY-MM-DD strings, UTC arithmetic) ───────────────────────────────

const ISO_DATE = /^(\d{4})-(\d{2})-(\d{2})$/

function parseIso(date: string): Date | null {
  const m = ISO_DATE.exec(date || '')
  if (!m) return null
  const d = new Date(Date.UTC(Number(m[1]), Number(m[2]) - 1, Number(m[3])))
  return Number.isNaN(d.getTime()) ? null : d
}

function toIso(d: Date): string {
  return d.toISOString().slice(0, 10)
}

/** Add whole months, clamping to the last day of the target month (31 Jan + 1 mo = 28/29 Feb). */
export function addMonthsIso(date: string, months: number): string {
  const d = parseIso(date)
  if (!d) return ''
  const day = d.getUTCDate()
  const target = new Date(Date.UTC(d.getUTCFullYear(), d.getUTCMonth() + months, 1))
  const lastDay = new Date(
    Date.UTC(target.getUTCFullYear(), target.getUTCMonth() + 1, 0),
  ).getUTCDate()
  target.setUTCDate(Math.min(day, lastDay))
  return toIso(target)
}

export function addDaysIso(date: string, days: number): string {
  const d = parseIso(date)
  if (!d) return ''
  d.setUTCDate(d.getUTCDate() + days)
  return toIso(d)
}

/** Last day of a lease that starts on `startDate` and runs `months` months (inclusive end date). */
export function computeEndDate(startDate: string, months: number): string {
  const next = addMonthsIso(startDate, months)
  return next ? addDaysIso(next, -1) : ''
}

/**
 * Lease length in months for a start and an inclusive end date. A trailing partial month counts
 * as a full month (registration is billed per month of term). Returns 0 when the range is invalid.
 */
export function monthsBetween(startDate: string, endDate: string): number {
  const start = parseIso(startDate)
  const endExclusive = parseIso(addDaysIso(endDate, 1))
  if (!start || !endExclusive || endExclusive <= start) return 0
  let months =
    (endExclusive.getUTCFullYear() - start.getUTCFullYear()) * 12 +
    (endExclusive.getUTCMonth() - start.getUTCMonth())
  if (addMonthsIso(startDate, months) > toIso(endExclusive)) months -= 1
  const remainder = addMonthsIso(startDate, months) < toIso(endExclusive)
  return Math.max(1, months + (remainder ? 1 : 0))
}

/** Effective end date of the form: the computed one, or the custom date. */
export function resolveEndDate(
  state: Pick<CreateLeaseFormState, 'startDate' | 'durationChoice' | 'customEndDate'>,
): string {
  if (state.durationChoice === 'custom') return state.customEndDate
  return computeEndDate(state.startDate, state.durationChoice)
}

/** Lease term in months for the preview (`term_months`). */
export function resolveTermMonths(
  state: Pick<CreateLeaseFormState, 'startDate' | 'durationChoice' | 'customEndDate'>,
): number {
  if (state.durationChoice !== 'custom') return state.durationChoice
  return monthsBetween(state.startDate, state.customEndDate)
}

/** Months covered by one billing period of a cadence. */
export function cadenceMonths(frequency: PaymentFrequency): number {
  switch (frequency) {
    case 'bimonthly':
      return 2
    case 'quarterly':
      return 3
    case 'quadrimonthly':
      return 4
    case 'semi_annually':
      return 6
    case 'annually':
      return 12
    default:
      return 1
  }
}

// ─── Rules ────────────────────────────────────────────────────────────────────

/** Legalization is available only for a residential lease whose rent is below the cap. */
export function isLegalizationAllowed(type: CreateLeaseType, rent: number): boolean {
  return type === 'residential' && rent < LEGALIZATION_RENT_CAP
}

/** The stamp page count is irrelevant on the residential legalization track. */
export function showsStampPages(type: CreateLeaseType, track: RegulatoryTrack): boolean {
  return !(type === 'residential' && track === 'legalisation')
}

/** Recurring-vs-one-time of a row: a direct lease has no first invoice, so every row recurs. */
export function effectiveRecurrence(row: FeeRow, mode: CreateLeaseMode): FeeRecurrence {
  return mode === 'direct' ? 'recurring' : row.recurrence
}

/** Signed amount of a fee row: discounts are negative. */
export function signedAmount(row: FeeRow): number {
  const amount = Math.abs(Number(row.amount) || 0)
  return row.kind === 'discount' ? -amount : amount
}

/** Fee rows that count (a positive amount). */
export function activeFees(fees: FeeRow[]): FeeRow[] {
  return fees.filter((f) => (Number(f.amount) || 0) > 0)
}

/** Advance months as sent to the backend: an explicit 0 means waived, so it is never dropped. */
export function clampAdvance(months: number): number {
  const n = Number(months)
  if (!Number.isFinite(n)) return 0
  return Math.min(MAX_ADVANCE_MONTHS, Math.max(0, Math.round(n)))
}

// ─── Preview params ───────────────────────────────────────────────────────────

export interface PreviewOptions {
  rent: number
  currency: string
  leaseType: CreateLeaseType
  compositionChoice?: string
  depositMonths: number
  prepaidMonths: number
  termMonths?: number
  feeQuantities?: Record<string, number>
  feeAmounts?: Record<string, number>
  customLines?: FirstInvoiceCustomLine[]
  /** Lease mode: preview the saved draft lease with this id from its own terms. */
  leaseId?: string
}

/**
 * Parameters for configApi.previewFirstInvoice. `feeCodes` is deliberately never sent: the
 * tenant's effective selection applies. Amounts are converted to minor units here.
 */
export function buildPreviewOptions(
  state: CreateLeaseFormState,
  currency: string,
  labels: { fee: string; discount: string },
): PreviewOptions {
  const residential = state.type === 'residential'
  const opts: PreviewOptions = {
    rent: toMinorUnits(Number(state.rent) || 0, currency),
    currency,
    leaseType: state.type,
    compositionChoice: residential ? state.track : undefined,
    depositMonths: Math.max(0, Number(state.depositMonths) || 0),
    prepaidMonths: clampAdvance(state.advanceMonths),
  }
  const term = resolveTermMonths(state)
  if (term > 0) opts.termMonths = term

  if (showsStampPages(state.type, state.track) && state.stampPages > 0) {
    opts.feeQuantities = { [STAMP_DUTY_CODE]: state.stampPages }
  }
  const feeAmounts: Record<string, number> = {}
  if (state.type === 'commercial' && state.keyMoney > 0) {
    feeAmounts[KEY_MONEY_CODE] = toMinorUnits(state.keyMoney, currency)
  }
  const charges = Number(state.chargesPerMonth) || 0
  if (charges > 0) feeAmounts[RECURRING_FEES_CODE] = toMinorUnits(charges, currency)
  for (const [code, o] of Object.entries(state.feeOverrides ?? {})) {
    feeAmounts[code] = toMinorUnits(overrideAmount(o, state.rent), currency)
  }
  if (Object.keys(feeAmounts).length) opts.feeAmounts = feeAmounts
  const lines = activeFees(state.fees)
    .filter((f) => f.recurrence === 'one_time')
    .map((f) => ({
      label: f.label.trim() || (f.kind === 'discount' ? labels.discount : labels.fee),
      amount: toMinorUnits(Math.abs(f.amount), currency),
      discount: f.kind === 'discount',
    }))
  if (lines.length) opts.customLines = lines
  return opts
}

// ─── Payload ──────────────────────────────────────────────────────────────────

function toRentalFee(row: FeeRow, recurring: boolean, fallbackLabel: string): RentalFee {
  return {
    name: row.label.trim() || fallbackLabel,
    amount: Math.abs(row.amount),
    feeType: recurring ? 'recurring' : 'one_time',
    frequency: recurring ? 'monthly' : undefined,
    mandatory: true,
    refundable: false,
    discount: row.kind === 'discount',
  }
}

export interface PartyRefs {
  renterId?: string
  newRenter?: CreateLeaseRequest['newRenter']
  prospectId?: string
  parties?: CreateLeaseRequest['parties']
}

export interface BuildRequestInput {
  state: CreateLeaseFormState
  mode: CreateLeaseMode
  propertyId: string
  unitId: string
  party: PartyRefs
  terms: LeaseTerms
  /** The resolved agency default; the override is only sent when the form deviates from it. */
  defaultCommission: { type: CommissionType; value: number } | null
  /** Tenant grace days; grace_days is only sent when the form deviates from it. */
  defaultGraceDays?: number | null
  labels: { fee: string; discount: string }
}

/** Assemble the CreateLeaseRequest the shared buildCreateLeasePayload turns into the wire shape. */
export function buildCreateLeaseRequest(input: BuildRequestInput): CreateLeaseRequest {
  const { state, mode, labels } = input
  const rows = activeFees(state.fees)
  const oneTime: RentalFee[] = []
  const recurring: RentalFee[] = []
  for (const row of rows) {
    const isRecurring = effectiveRecurrence(row, mode) === 'recurring'
    const fallback = row.kind === 'discount' ? labels.discount : labels.fee
    ;(isRecurring ? recurring : oneTime).push(toRentalFee(row, isRecurring, fallback))
  }
  const charges = Math.max(0, Number(state.chargesPerMonth) || 0)

  const residential = state.type === 'residential'
  const feeQuantities: Record<string, number> = {}
  const feeAmounts: Record<string, number> = {}
  if (mode === 'prospect') {
    if (showsStampPages(state.type, state.track) && state.stampPages > 0) {
      feeQuantities[STAMP_DUTY_CODE] = state.stampPages
    }
    if (state.type === 'commercial' && state.keyMoney > 0) {
      feeAmounts[KEY_MONEY_CODE] = state.keyMoney
    }
    if (charges > 0) feeAmounts[RECURRING_FEES_CODE] = charges
    for (const [code, o] of Object.entries(state.feeOverrides ?? {})) {
      feeAmounts[code] = overrideAmount(o, state.rent)
    }
  }
  // A direct lease has no first invoice: the charges are a plain monthly recurring fee.
  if (mode === 'direct' && charges > 0) {
    recurring.unshift({
      name: SERVICE_CHARGES_NAME,
      amount: charges,
      feeType: 'recurring',
      frequency: 'monthly',
      mandatory: true,
      refundable: false,
      discount: false,
    })
  }

  const def = input.defaultCommission
  const commissionChanged = def
    ? def.type !== state.commissionType || def.value !== state.commissionValue
    : state.commissionValue > 0
  const commissionOverride =
    commissionChanged && state.commissionValue > 0
      ? state.commissionType === 'fixed'
        ? { type: 'fixed' as const, amount: state.commissionValue }
        : { type: 'percent' as const, ratePercent: state.commissionValue }
      : undefined

  // grace_days (0..31) is a per-lease payment-profile field; only a deviation from the tenant default is stored.
  const graceOverride =
    input.defaultGraceDays != null &&
    typeof state.graceDays === 'number' &&
    state.graceDays !== input.defaultGraceDays
      ? Math.min(31, Math.max(0, Math.round(state.graceDays)))
      : undefined

  const request: CreateLeaseRequest = {
    propertyId: input.propertyId,
    unitId: input.unitId,
    renterId: input.party.renterId || undefined,
    newRenter: input.party.newRenter || undefined,
    prospectId: input.party.prospectId || undefined,
    parties: input.party.parties,
    type: state.type,
    compositionChoice: mode === 'prospect' && residential ? state.track : undefined,
    commissionOverride,
    status: 'draft',
    startDate: state.startDate,
    endDate: resolveEndDate(state),
    rentAmount: Number(state.rent) || 0,
    securityDeposit: Math.max(0, Math.round((Number(state.depositMonths) || 0) * state.rent)),
    depositCustody: state.depositCustody,
    rentWithholdingFrom: state.withholds ? state.withholdingFrom || state.startDate || undefined : undefined,
    paymentDay: state.dueDay || 1,
    paymentFrequency: state.frequency,
    settings: {
      payment_profile: {
        basis: state.basis,
        frequency: state.frequency,
        due_day: state.dueDay || 1,
        ...(graceOverride !== undefined ? { grace_days: graceOverride } : {}),
        first_payment: {
          deposit_months: Math.max(0, Number(state.depositMonths) || 0),
          // An explicit 0 = advance rent waived (the backend keeps it, unlike an absent value).
          prepaid_rent_months: clampAdvance(state.advanceMonths),
        },
      },
    },
    firstPayment: {
      feeQuantities,
      feeAmounts,
      skip: mode === 'direct',
    },
    terms: { ...input.terms, duration: resolveTermMonths(state) || input.terms.duration },
    fees: { oneTimeFees: oneTime, recurringFees: recurring },
  }
  return request
}

// ─── State defaults ───────────────────────────────────────────────────────────

let rowSeq = 0
export function newFeeRow(mode: CreateLeaseMode): FeeRow {
  rowSeq += 1
  return {
    id: `fee-${rowSeq}`,
    label: '',
    amount: 0,
    kind: 'fee',
    recurrence: mode === 'direct' ? 'recurring' : 'one_time',
  }
}

export function defaultFormState(): CreateLeaseFormState {
  return {
    type: 'residential',
    startDate: '',
    durationChoice: 12,
    customEndDate: '',
    basis: 'advance',
    frequency: 'monthly',
    dueDay: 1,
    rent: 0,
    depositMonths: 2,
    depositCustody: 'held_by_agency',
    withholds: false,
    withholdingFrom: '',
    advanceMonths: 1,
    commissionType: 'percent',
    commissionValue: 0,
    track: 'enregistrement',
    stampPages: DEFAULT_STAMP_PAGES,
    keyMoney: 0,
    chargesPerMonth: 0,
    graceDays: null,
    feeOverrides: {},
    fees: [],
  }
}

// ─── Billing timeline ─────────────────────────────────────────────────────────

export type TimelineKey = 'signed' | 'start' | 'firstRent'
export interface TimelineItem {
  key: TimelineKey
  /** YYYY-MM-DD, or null when the moment has no fixed date (signature). */
  date: string | null
}

/**
 * Billing timeline shown in the right panel.
 *  - prospect: contract signed (first invoice due) -> lease starts (covered by advance rent,
 *    only when advance rent is paid) -> first regular rent due (start + max(advance, cadence)).
 *  - direct: lease starts -> first rent due (no first invoice; billed from the first period).
 */
export function buildTimeline(
  mode: CreateLeaseMode,
  startDate: string,
  advanceMonths: number,
  frequency: PaymentFrequency,
  basis: BillingBasis,
): TimelineItem[] {
  if (mode === 'direct') {
    const firstRent =
      basis === 'arrears' ? addMonthsIso(startDate, cadenceMonths(frequency)) : startDate
    return [
      { key: 'start', date: startDate || null },
      { key: 'firstRent', date: firstRent || null },
    ]
  }
  const items: TimelineItem[] = [{ key: 'signed', date: null }]
  if (advanceMonths > 0) items.push({ key: 'start', date: startDate || null })
  const covered = Math.max(advanceMonths, cadenceMonths(frequency))
  items.push({ key: 'firstRent', date: addMonthsIso(startDate, covered) || null })
  return items
}
