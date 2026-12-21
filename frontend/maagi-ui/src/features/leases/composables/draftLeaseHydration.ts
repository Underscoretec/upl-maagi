/**
 * Maps the raw (snake_case) draft lease saved by PUT /prospects/:id/lease-terms back onto the
 * create-lease form, so an agent re-opening a prospect continues where they left off.
 * Pure: no Vue or network imports.
 */
import type { DepositCustody, LeaseTerms } from '@/types/lease'
import type { BillingBasis, PaymentFrequency } from '@/services/leaseDefaultsApi'
import { fromMinorUnits } from '@/utils/currency'
import {
  computeEndDate,
  KEY_MONEY_CODE,
  monthsBetween,
  RECURRING_FEES_CODE,
  STAMP_DUTY_CODE,
  type CreateLeaseFormState,
  type FeeRow,
} from './createLeaseTerms'

type Raw = Record<string, unknown>
interface RawMoney {
  amount?: number
  currency?: string
}

export interface DraftLeaseHydration {
  unitId: string
  propertyId: string
  form: Partial<CreateLeaseFormState>
  terms: Partial<LeaseTerms>
  petsAllowed?: boolean
  subletAllowed?: boolean
}

const obj = (v: unknown): Raw => (v && typeof v === 'object' ? (v as Raw) : {})
const num = (v: unknown): number | undefined => (typeof v === 'number' ? v : undefined)
const str = (v: unknown): string | undefined => (typeof v === 'string' && v ? v : undefined)
const day = (v: unknown): string => (typeof v === 'string' ? v.slice(0, 10) : '')

function whole(m: unknown, currency: string): number {
  const money = obj(m) as RawMoney
  return fromMinorUnits(money.amount ?? 0, money.currency || currency)
}

function feeRows(list: unknown, recurrence: FeeRow['recurrence'], currency: string): FeeRow[] {
  if (!Array.isArray(list)) return []
  return list.map((f, i) => {
    const row = obj(f)
    return {
      id: `hydrated-${recurrence}-${i}`,
      label: str(row.name) ?? '',
      amount: whole(row.amount, currency),
      kind: row.discount === true ? 'discount' : 'fee',
      recurrence,
    }
  })
}

export function draftLeaseToForm(lease: Raw, currency: string): DraftLeaseHydration {
  const settings = obj(lease.settings)
  const profile = obj(settings.payment_profile)
  const profileFirst = obj(profile.first_payment)
  const first = obj(settings.first_payment)
  const quantities = obj(first.fee_quantities)
  const amounts = obj(first.fee_amounts)
  const conditions = obj(lease.rental_conditions)
  const fees = obj(conditions.fees)

  const rent = whole(lease.monthly_rent, currency)
  const form: Partial<CreateLeaseFormState> = { rent }

  const leaseType = str(lease.lease_type)
  if (leaseType === 'residential' || leaseType === 'commercial') form.type = leaseType
  const track = str(lease.composition_choice)
  if (track === 'enregistrement' || track === 'legalisation') form.track = track

  const basis = str(profile.basis)
  if (basis === 'advance' || basis === 'arrears') form.basis = basis as BillingBasis
  const frequency = str(profile.frequency)
  if (frequency) form.frequency = frequency as PaymentFrequency
  const dueDay = num(profile.due_day)
  if (dueDay && dueDay > 0) form.dueDay = Math.min(28, dueDay)

  const deposit = whole(lease.security_deposit, currency)
  // The stored payment profile is a sparse delta: 0 / absent means "inherited", not "no deposit".
  // Derive the months from the lease's deposit amount instead (the lease carries the real deposit).
  const storedDeposit = num(profileFirst.deposit_months)
  if (storedDeposit != null && storedDeposit > 0) form.depositMonths = storedDeposit
  else if (rent > 0) form.depositMonths = Math.round((deposit / rent) * 100) / 100
  // Unlike the deposit, an explicit 0 here is a real value (advance rent waived): the backend keeps
  // a 0 *int. Only an ABSENT value means "inherited" and leaves the form on the agency default.
  const prepaid = num(profileFirst.prepaid_rent_months)
  if (prepaid != null) form.advanceMonths = prepaid
  const graceDays = num(profile.grace_days)
  if (graceDays != null) form.graceDays = graceDays
  const custody = str(lease.deposit_custody)
  if (custody) form.depositCustody = custody as DepositCustody
  const withholding = lease.rent_withholding as { from?: string } | null | undefined
  if (withholding?.from) {
    form.withholds = true
    form.withholdingFrom = withholding.from.slice(0, 10)
  }

  const pages = num(quantities[STAMP_DUTY_CODE])
  if (pages != null) form.stampPages = pages
  const keyMoney = num(amounts[KEY_MONEY_CODE])
  form.keyMoney = keyMoney != null ? fromMinorUnits(keyMoney, currency) : 0
  // Edited catalog fees (agency fee, application fee...): stored as plain amounts, re-expressed
  // as a factor by the fee rows.
  const overrides: CreateLeaseFormState['feeOverrides'] = {}
  for (const [code, value] of Object.entries(amounts)) {
    if (code === KEY_MONEY_CODE || code === RECURRING_FEES_CODE || typeof value !== 'number') continue
    overrides[code] = { mode: 'amount', value: fromMinorUnits(value, currency) }
  }
  form.feeOverrides = overrides
  const charges = num(amounts[RECURRING_FEES_CODE])
  form.chargesPerMonth = charges != null ? fromMinorUnits(charges, currency) : 0

  const start = day(lease.start_date)
  const end = day(lease.end_date)
  if (start) form.startDate = start
  if (start && end) {
    const months = monthsBetween(start, end)
    if ((months === 12 || months === 24 || months === 36) && computeEndDate(start, months) === end) {
      form.durationChoice = months
    } else {
      form.durationChoice = 'custom'
      form.customEndDate = end
    }
  }

  form.fees = [
    ...feeRows(fees.one_time_fees, 'one_time', currency),
    ...feeRows(fees.recurring_fees, 'recurring', currency),
  ]

  const leaseTerms = obj(lease.lease_terms)
  const terms: Partial<LeaseTerms> = {}
  if (typeof leaseTerms.auto_renewal === 'boolean') terms.autoRenewal = leaseTerms.auto_renewal
  const notice = num(leaseTerms.termination_notice_days)
  if (notice != null) terms.noticePeriod = notice
  const grace = num(leaseTerms.grace_period_days)
  if (grace != null) terms.lateFeeGracePeriod = grace

  return {
    unitId: str(lease.unit_id) ?? '',
    propertyId: str(lease.property_id) ?? '',
    form,
    terms,
    petsAllowed: typeof leaseTerms.pets_allowed === 'boolean' ? leaseTerms.pets_allowed : undefined,
    subletAllowed:
      typeof leaseTerms.sublet_allowed === 'boolean' ? leaseTerms.sublet_allowed : undefined,
  }
}
