import { z } from 'zod'
import { phoneError } from '@/lib/phone'

import type { ApiEngagement } from '@/features/engagements/types'
import { fromMinorUnits as fromMinor } from '@/features/properties/create/units'
import {
  BILLING_BASES,
  DEPOSIT_CUSTODIES,
  LEASE_TYPES,
  PARTY_ROLES,
  PAYMENT_FREQUENCIES,
  type ApiCommissionRule,
  type ApiWithholdingRule,
  type CreateLeasePayload,
  type LeaseTermsPayload,
  type LeaseType,
  type PartyRole,
  type PaymentFrequency,
  type RentalFeePayload,
} from '../types'
import {
  defaultEndDate,
  isAmount,
  isDay,
  isWhole,
  parseAmount,
  toMinor,
  toTimestamp,
} from './schema'

/**
 * New Lease (the old app's "direct" lease, CreateLeaseForm mode="direct"): a
 * lease billed from its first rent period, with no proforma and no first
 * invoice. Its form values, rules and POST /leases body. Messages are i18n
 * keys; FormMessage translates them.
 */

/** Duration choices: whole years, or an end date picked by hand. */
export const DURATIONS = ['12', '24', '36', 'custom'] as const
export type Duration = (typeof DURATIONS)[number]

/** Due days offered: 1 to 28, so every month has the day. */
export const DUE_DAYS = Array.from({ length: 28 }, (_, i) => String(i + 1))
export const MAX_GRACE_DAYS = 31
export const MAX_DEPOSIT_MONTHS = 24

export const NOTICE_DAYS = ['7', '14', '30', '60', '90'] as const

/** rental_conditions.utilities_included values the old form offered. */
export const UTILITIES = [
  'water',
  'electricity',
  'gas',
  'internet',
  'trash',
  'sewage',
  'heating',
  'cooling',
] as const

/** Name of the recurring fee that carries the monthly charges (the old app's). */
export const SERVICE_CHARGES_NAME = 'Charges locatives'

export const PARTY_MODES = ['existing', 'new', 'prospect'] as const
export type PartyMode = (typeof PARTY_MODES)[number]

/** Roles that live in the unit (lease_party.go CanOccupy), for max_occupants. */
const OCCUPYING_ROLES: readonly PartyRole[] = ['co_renter', 'occupant']
/** Roles that answer for the rent (lease_party.go IsFinanciallyResponsible). */
export const PAYING_ROLES: readonly PartyRole[] = ['co_renter', 'guarantor', 'cosigner']

const newRenter = z.object({
  renter_type: z.enum(['individual', 'company']),
  first_name: z.string(),
  last_name: z.string(),
  company_name: z.string(),
  email: z.string(),
  phone: z.string(),
})

const feeRow = z.object({
  name: z.string(),
  amount: z.string(),
  kind: z.enum(['fee', 'discount']),
})
export type DirectFeeRow = z.infer<typeof feeRow>

const partyRow = z.object({
  renter_id: z.string(),
  role: z.enum(PARTY_ROLES),
})
export type PartyRow = z.infer<typeof partyRow>

export interface DirectLeaseRules {
  currency: string
  /** Today (YYYY-MM-DD, UTC). */
  today: string
}

/** A number with at most two decimals, from 0 to `max`. */
function isPercent(text: string, max: number): boolean {
  const n = parseAmount(text)
  return Number.isFinite(n) && n >= 0 && n <= max && Math.abs(n * 100 - Math.round(n * 100)) < 1e-6
}

const optional = (text: string) => text.trim() === ''

export function directLeaseSchema(rules: DirectLeaseRules) {
  const { currency } = rules
  return z
    .object({
      as_draft: z.boolean(),
      renter_mode: z.enum(PARTY_MODES),
      renter_id: z.string(),
      new_renter: newRenter,
      prospect_id: z.string(),
      parties: z.array(partyRow),
      engagement_id: z.string().min(1, { error: 'leases.form.validation.propertyRequired' }),
      property_id: z.string(),
      unit_id: z.string().min(1, { error: 'leases.form.validation.unitRequired' }),
      lease_type: z.enum(LEASE_TYPES),
      start_date: z
        .string()
        .min(1, { error: 'leases.form.validation.startRequired' })
        .refine((v) => !v || isDay(v), { error: 'leases.form.validation.dateInvalid' }),
      duration: z.enum(DURATIONS),
      end_date: z.string(),
      withholds: z.boolean(),
      withholding_from: z.string(),
      frequency: z.enum(PAYMENT_FREQUENCIES),
      basis: z.enum(BILLING_BASES),
      due_day: z.string(),
      grace_days: z.string(),
      monthly_rent: z
        .string()
        .min(1, { error: 'leases.form.validation.rentRequired' })
        .refine((v) => !v || isAmount(v, currency), {
          error: 'leases.form.validation.amountInvalid',
        }),
      deposit_months: z.string(),
      deposit_custody: z.enum(DEPOSIT_CUSTODIES),
      commission_type: z.enum(['percent', 'fixed']),
      commission_value: z.string(),
      charges: z.string(),
      fees: z.array(feeRow),
      auto_renewal: z.boolean(),
      notice_days: z.enum(NOTICE_DAYS),
      rent_increase: z.string(),
      late_fee: z.string(),
      utilities: z.array(z.enum(UTILITIES)),
      pets_allowed: z.boolean(),
      pet_deposit: z.string(),
      pet_fee: z.string(),
      sublet_allowed: z.boolean(),
    })
    .superRefine((v, ctx) => {
      const issue = (path: (string | number)[], message: string) =>
        ctx.addIssue({ code: 'custom', path, message })

      // --- who rents -------------------------------------------------------------
      if (!v.as_draft) {
        if (v.renter_mode === 'existing') {
          if (!v.renter_id) issue(['renter_id'], 'leases.form.validation.renterRequired')
        } else if (v.renter_mode === 'prospect') {
          if (!v.prospect_id) issue(['prospect_id'], 'leases.form.validation.prospectRequired')
        } else {
          const r = v.new_renter
          if (r.renter_type === 'company') {
            if (!r.company_name.trim())
              issue(['new_renter', 'company_name'], 'leases.form.validation.companyRequired')
          } else {
            if (!r.first_name.trim())
              issue(['new_renter', 'first_name'], 'leases.form.validation.firstNameRequired')
            if (!r.last_name.trim())
              issue(['new_renter', 'last_name'], 'leases.form.validation.lastNameRequired')
          }
          if (!r.email.trim())
            issue(['new_renter', 'email'], 'leases.form.validation.emailRequired')
          else if (!z.email().safeParse(r.email.trim()).success)
            issue(['new_renter', 'email'], 'leases.form.validation.emailInvalid')
          if (!r.phone.trim())
            issue(['new_renter', 'phone'], 'leases.form.validation.phoneRequired')
          else {
            const problem = phoneError(r.phone)
            if (problem) issue(['new_renter', 'phone'], problem)
          }
        }
      }
      const seen = new Set<string>()
      v.parties.forEach((party, i) => {
        if (!party.renter_id)
          issue(['parties', i, 'renter_id'], 'leases.form.validation.partyRenterRequired')
        else if (
          seen.has(party.renter_id) ||
          (!v.as_draft && v.renter_mode === 'existing' && party.renter_id === v.renter_id)
        )
          issue(['parties', i, 'renter_id'], 'leases.form.validation.partyDuplicate')
        seen.add(party.renter_id)
      })

      // --- when ------------------------------------------------------------------
      const end = resolvedEndDate(v)
      if (v.duration === 'custom') {
        if (!v.end_date) issue(['end_date'], 'leases.form.validation.endRequired')
        else if (!isDay(v.end_date)) issue(['end_date'], 'leases.form.validation.dateInvalid')
        else if (isDay(v.start_date) && v.end_date <= v.start_date)
          issue(['end_date'], 'leases.form.validation.endBeforeStart')
      }
      // The backend refuses to activate a lease that has ended (domain Lease.Activate).
      if (end && end <= rules.today)
        issue([v.duration === 'custom' ? 'end_date' : 'duration'], 'leases.form.validation.endPast')
      if (v.withholds && v.withholding_from) {
        if (!isDay(v.withholding_from))
          issue(['withholding_from'], 'leases.form.validation.dateInvalid')
        else if (end && v.withholding_from > end)
          issue(['withholding_from'], 'leases.form.validation.withholdingAfterEnd')
      }

      // --- payment terms ---------------------------------------------------------
      if (!DUE_DAYS.includes(v.due_day)) issue(['due_day'], 'leases.form.validation.dueDayInvalid')
      if (!isWhole(v.grace_days) || Number(v.grace_days) > MAX_GRACE_DAYS)
        issue(['grace_days'], 'leases.form.validation.graceInvalid')

      // --- money -----------------------------------------------------------------
      if (!isWhole(v.deposit_months) || Number(v.deposit_months) > MAX_DEPOSIT_MONTHS)
        issue(['deposit_months'], 'leases.form.validation.depositMonthsInvalid')
      if (!optional(v.commission_value)) {
        const ok =
          v.commission_type === 'percent'
            ? isPercent(v.commission_value, 100)
            : isAmount(v.commission_value, currency, true)
        if (!ok)
          issue(
            ['commission_value'],
            v.commission_type === 'percent'
              ? 'leases.form.validation.percentInvalid'
              : 'leases.form.validation.amountNotValid',
          )
      }
      if (!optional(v.charges) && !isAmount(v.charges, currency, true))
        issue(['charges'], 'leases.form.validation.amountNotValid')
      v.fees.forEach((fee, i) => {
        if (!isAmount(fee.amount, currency))
          issue(['fees', i, 'amount'], 'leases.form.validation.amountInvalid')
      })

      // --- additional terms ------------------------------------------------------
      if (!optional(v.rent_increase) && !isPercent(v.rent_increase, 100))
        issue(['rent_increase'], 'leases.form.validation.percentInvalid')
      for (const key of ['late_fee', 'pet_deposit', 'pet_fee'] as const) {
        if (!optional(v[key]) && !isAmount(v[key], currency, true))
          issue([key], 'leases.form.validation.amountNotValid')
      }
    })
}

export type DirectLeaseValues = z.infer<ReturnType<typeof directLeaseSchema>>

/** The agency's settings the form starts from. */
export interface DirectLeaseDefaults {
  frequency: PaymentFrequency
  basis: (typeof BILLING_BASES)[number]
  dueDay: number
  /** null when the agency's grace days are unknown. */
  graceDays: number | null
  depositMonths: number
  /** Who holds a deposit by default (agency setting, else the country's). */
  custody: 'held_by_agency' | 'held_by_owner'
}

export function emptyDirectLease(today: string, d: DirectLeaseDefaults): DirectLeaseValues {
  return {
    as_draft: false,
    renter_mode: 'existing',
    renter_id: '',
    new_renter: {
      renter_type: 'individual',
      first_name: '',
      last_name: '',
      company_name: '',
      email: '',
      phone: '',
    },
    prospect_id: '',
    parties: [],
    engagement_id: '',
    property_id: '',
    unit_id: '',
    lease_type: 'residential',
    start_date: today,
    duration: '12',
    end_date: '',
    withholds: false,
    withholding_from: '',
    frequency: d.frequency,
    basis: d.basis,
    due_day: String(Math.min(28, Math.max(1, d.dueDay))),
    grace_days: d.graceDays == null ? '' : String(d.graceDays),
    monthly_rent: '',
    deposit_months: String(d.depositMonths),
    deposit_custody: d.depositMonths > 0 ? d.custody : 'no_deposit_required',
    commission_type: 'percent',
    commission_value: '',
    charges: '',
    fees: [],
    auto_renewal: false,
    notice_days: '30',
    rent_increase: '',
    late_fee: '',
    utilities: [],
    pets_allowed: false,
    pet_deposit: '',
    pet_fee: '',
    sublet_allowed: false,
  }
}

/** The lease's last day: from the duration, or the one picked. '' while unknown. */
export function resolvedEndDate(
  v: Pick<DirectLeaseValues, 'start_date' | 'duration' | 'end_date'>,
) {
  if (v.duration === 'custom') return isDay(v.end_date) ? v.end_date : ''
  return isDay(v.start_date) ? defaultEndDate(v.start_date, Number(v.duration)) : ''
}

/** Months one billing period covers. */
export function cadenceMonths(frequency: PaymentFrequency): number {
  const months: Record<PaymentFrequency, number> = {
    monthly: 1,
    bimonthly: 2,
    quarterly: 3,
    quadrimonthly: 4,
    semi_annually: 6,
    annually: 12,
  }
  return months[frequency]
}

/** The same day `months` later, clamped to the month's last day. */
export function addMonths(day: string, months: number): string {
  const [y, m, d] = day.split('-').map(Number)
  const date = new Date(Date.UTC(y!, m! - 1 + months, 1))
  const last = new Date(Date.UTC(date.getUTCFullYear(), date.getUTCMonth() + 1, 0)).getUTCDate()
  date.setUTCDate(Math.min(d!, last))
  return date.toISOString().slice(0, 10)
}

/**
 * The billing timeline of a direct lease: it starts, then the first rent is
 * due (at the start in advance, a period later in arrears). No first invoice.
 */
export function directTimeline(v: Pick<DirectLeaseValues, 'start_date' | 'frequency' | 'basis'>) {
  if (!isDay(v.start_date)) return null
  const firstRent =
    v.basis === 'arrears' ? addMonths(v.start_date, cadenceMonths(v.frequency)) : v.start_date
  return { start: v.start_date, firstRent }
}

// --- commission --------------------------------------------------------------------

/** The commission that applies by default; value in major units ('' for tiered). */
export interface DefaultCommission {
  type: 'percent' | 'fixed' | 'tiered'
  value: string
  source: 'rule' | 'engagement'
}

/**
 * The default agency commission, as billing resolves it: an authored rule
 * first, else the rental engagement's commission. null when neither has one.
 */
export function resolveDefaultCommission(
  rule: ApiCommissionRule | null,
  engagement: ApiEngagement | null,
  currency: string,
): DefaultCommission | null {
  if (rule) {
    if (rule.calc_type === 'fixed' && rule.amount)
      return {
        type: 'fixed',
        value: fromMinor(rule.amount.amount, rule.amount.currency || currency),
        source: 'rule',
      }
    if (rule.calc_type === 'percentage' && typeof rule.rate_percent === 'number')
      return { type: 'percent', value: String(rule.rate_percent), source: 'rule' }
    if (rule.calc_type === 'tiered') return { type: 'tiered', value: '', source: 'rule' }
  }
  if (!engagement) return null
  if (engagement.commission_type === 'tiered')
    return { type: 'tiered', value: '', source: 'engagement' }
  if (engagement.commission_type === 'fixed')
    return engagement.commission_amount && engagement.commission_amount > 0
      ? { type: 'fixed', value: String(engagement.commission_amount), source: 'engagement' }
      : null
  return engagement.commission_rate && engagement.commission_rate > 0
    ? { type: 'percent', value: String(engagement.commission_rate), source: 'engagement' }
    : null
}

/** The commission typed, if it differs from the default (else nothing is sent). */
function commissionOverride(
  v: DirectLeaseValues,
  currency: string,
  def: DefaultCommission | null,
): CreateLeasePayload['commission_override'] {
  if (optional(v.commission_value)) return undefined
  const value = parseAmount(v.commission_value)
  if (!(value > 0)) return undefined
  const same =
    def &&
    def.type === v.commission_type &&
    Number.isFinite(parseAmount(def.value)) &&
    parseAmount(def.value) === value
  if (same) return undefined
  return v.commission_type === 'percent'
    ? { type: 'percent', rate_percent: value }
    : { type: 'fixed', amount: { amount: toMinor(v.commission_value, currency), currency } }
}

/** What the commission comes to per month, in minor units; null when unknown. */
export function commissionPerMonth(v: DirectLeaseValues, currency: string): number | null {
  if (optional(v.commission_value)) return null
  const value = parseAmount(v.commission_value)
  if (!(value > 0)) return null
  if (v.commission_type === 'fixed') return toMinor(v.commission_value, currency)
  if (!isAmount(v.monthly_rent, currency)) return null
  return Math.round((toMinor(v.monthly_rent, currency) * value) / 100)
}

// --- withholding -------------------------------------------------------------------

/** May this renter withhold the owner's tax from the rent on this lease type? */
export function withholdingAllowed(
  rule: ApiWithholdingRule | null,
  renterType: string | undefined,
  leaseType: LeaseType,
): boolean {
  if (!rule || !renterType) return false
  if (!rule.renter_types.includes(renterType)) return false
  return rule.lease_types.length === 0 || rule.lease_types.includes(leaseType)
}

// --- the money of each period ------------------------------------------------------

const money = (text: string, currency: string) =>
  !optional(text) && isAmount(text, currency, true) ? toMinor(text, currency) : 0

/** Charges + recurring fees − discounts, per month, in minor units. */
export function recurringPerMonth(v: DirectLeaseValues, currency: string): number {
  const rows = v.fees.reduce((sum, fee) => {
    const amount = isAmount(fee.amount, currency) ? toMinor(fee.amount, currency) : 0
    return sum + (fee.kind === 'discount' ? -amount : amount)
  }, 0)
  return money(v.charges, currency) + rows
}

/** Rent + charges + fees for one billing period, in minor units; null without a rent. */
export function billedPerPeriod(v: DirectLeaseValues, currency: string): number | null {
  if (!isAmount(v.monthly_rent, currency)) return null
  return (
    (toMinor(v.monthly_rent, currency) + recurringPerMonth(v, currency)) *
    cadenceMonths(v.frequency)
  )
}

// --- the request -------------------------------------------------------------------

export interface DirectPayloadContext {
  currency: string
  defaultCommission: DefaultCommission | null
  /** The agency's grace days: grace_days is sent only when the lease differs. */
  defaultGraceDays: number | null
  /** Names of a fee or a discount left without one. */
  labels: { fee: string; discount: string }
}

/**
 * POST /leases for a direct lease, and the other renters to add once it
 * exists (POST /leases/:id/parties). The lease is a draft; the first payment
 * is skipped (settings.first_payment.skip): billing starts with the first
 * rent period.
 */
export function toDirectLeasePayload(
  v: DirectLeaseValues,
  ctx: DirectPayloadContext,
): { payload: CreateLeasePayload; parties: { renter_id: string; role: PartyRole }[] } {
  const { currency } = ctx
  const rent = toMinor(v.monthly_rent, currency)
  const depositMonths = Number(v.deposit_months)
  const amountOf = (text: string) => ({ amount: toMinor(text, currency), currency })

  const recurring: RentalFeePayload[] = []
  const charges = money(v.charges, currency)
  if (charges > 0)
    recurring.push({
      name: SERVICE_CHARGES_NAME,
      amount: { amount: charges, currency },
      fee_type: 'recurring',
      frequency: 'monthly',
      refundable: false,
      mandatory: true,
      tax_exempt: false,
    })
  for (const fee of v.fees) {
    const discount = fee.kind === 'discount'
    recurring.push({
      name: fee.name.trim() || (discount ? ctx.labels.discount : ctx.labels.fee),
      amount: amountOf(fee.amount),
      fee_type: 'recurring',
      frequency: 'monthly',
      refundable: false,
      mandatory: true,
      tax_exempt: false,
      ...(discount ? { discount: true } : {}),
    })
  }

  const grace = Number(v.grace_days)
  const occupants =
    (v.as_draft ? 0 : 1) + v.parties.filter((p) => OCCUPYING_ROLES.includes(p.role)).length

  const leaseTerms: LeaseTermsPayload = {
    payment_day: Number(v.due_day),
    payment_frequency: v.frequency,
    grace_period_days: grace,
    late_fee_percentage: money(v.late_fee, currency) > 0 ? 0 : 200,
    auto_renewal: v.auto_renewal,
    termination_notice_days: Number(v.notice_days),
    ...(optional(v.rent_increase)
      ? {}
      : { rent_increase_on_renewal: Math.round(parseAmount(v.rent_increase) * 100) }),
    ...(money(v.late_fee, currency) > 0 ? { late_fee_amount: amountOf(v.late_fee) } : {}),
    pets_allowed: v.pets_allowed,
    smoking_allowed: false,
    utilities_included: [...v.utilities],
    special_conditions: [],
    sublet_allowed: v.sublet_allowed,
    renewable: v.auto_renewal,
    renewal_notice_period: 30,
    max_occupants: Math.max(1, occupants),
    security_deposit_refundable: true,
  }

  const party = v.as_draft
    ? {}
    : v.renter_mode === 'existing'
      ? { renter_id: v.renter_id }
      : v.renter_mode === 'prospect'
        ? { prospect_id: v.prospect_id }
        : {
            new_renter: {
              renter_type: v.new_renter.renter_type,
              first_name:
                v.new_renter.renter_type === 'company' ? '' : v.new_renter.first_name.trim(),
              last_name:
                v.new_renter.renter_type === 'company' ? '' : v.new_renter.last_name.trim(),
              ...(v.new_renter.renter_type === 'company'
                ? { company_name: v.new_renter.company_name.trim() }
                : {}),
              email: v.new_renter.email.trim(),
              phone: v.new_renter.phone.trim(),
            },
          }

  const end = resolvedEndDate(v)
  const override = commissionOverride(v, currency, ctx.defaultCommission)
  const payload: CreateLeasePayload = {
    property_id: v.property_id,
    unit_id: v.unit_id,
    engagement_id: v.engagement_id,
    ...party,
    monthly_rent: { amount: rent, currency },
    security_deposit: { amount: rent * depositMonths, currency },
    deposit_custody: depositMonths > 0 ? v.deposit_custody : 'no_deposit_required',
    start_date: toTimestamp(v.start_date),
    end_date: toTimestamp(end),
    lease_type: v.lease_type,
    lease_terms: leaseTerms,
    rental_conditions: {
      utilities_included: [...v.utilities],
      ...(recurring.length > 0 ? { fees: { one_time_fees: [], recurring_fees: recurring } } : {}),
      ...(v.pets_allowed && money(v.pet_deposit, currency) > 0
        ? { pet_deposit: amountOf(v.pet_deposit) }
        : {}),
      ...(v.pets_allowed && money(v.pet_fee, currency) > 0
        ? { pet_rent_surcharge: amountOf(v.pet_fee) }
        : {}),
    },
    settings: {
      payment_profile: {
        basis: v.basis,
        frequency: v.frequency,
        due_day: Number(v.due_day),
        ...(ctx.defaultGraceDays == null || grace !== ctx.defaultGraceDays
          ? { grace_days: grace }
          : {}),
        first_payment: { deposit_months: depositMonths },
      },
      first_payment: { skip: true },
    },
    ...(v.withholds && !v.as_draft
      ? { rent_withholding: { from: toTimestamp(v.withholding_from || v.start_date) } }
      : {}),
    ...(override ? { commission_override: override } : {}),
  }
  return {
    payload,
    parties: v.parties.map((p) => ({ renter_id: p.renter_id, role: p.role })),
  }
}
