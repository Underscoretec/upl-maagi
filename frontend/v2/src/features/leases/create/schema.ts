import { z } from 'zod'
import { phoneError } from '@/lib/phone'

import { matchesPattern } from '@/features/renters/countryForms'
import { postalAddressPayload } from '@/features/renters/edit'
import { ADDRESS_KEYS } from '@/features/renters/schemas'
import { isPersonType } from '@/features/renters/types'
import { currencyDigits, fromMinorUnits as fromMinor } from '@/features/properties/create/units'
import { NOTICE_DAYS, PARTY_ROLES } from './options'
import {
  FEE_FREQUENCIES,
  LEASE_TYPES,
  NEW_LEASE_CUSTODIES,
  PAYMENT_FREQUENCIES,
  type ApiFinancialDefaults,
  type ApiLease,
  type CreateLeasePayload,
  type FirstInvoicePreviewInput,
  type LeaseType,
  type NewRenterPayload,
  type PaymentFrequency,
  type RentalFeePayload,
} from '../types'

// Messages are i18n keys; FormMessage translates them.

/** The most months of rent the deposit or the advance may hold (a sanity bound, not a backend rule). */
export const MAX_MONTHS = 24

/** "1 500", "1 500,5", "1500.5" → a number; NaN when it is not one. */
export function parseAmount(text: string): number {
  const cleaned = text
    .trim()
    .replace(/[\s\u00a0\u202f]/g, '')
    .replace(',', '.')
  return cleaned === '' ? Number.NaN : Number(cleaned)
}

/** An amount typed in major units → minor units (XOF has none, EUR 2); NaN when it is not one. */
export function toMinor(text: string, currency: string): number {
  const n = parseAmount(text)
  return Number.isFinite(n) ? Math.round(n * 10 ** currencyDigits(currency)) : Number.NaN
}

/** Does the text hold an amount with no more decimals than the currency has? */
export function isAmount(text: string, currency: string, allowZero = false): boolean {
  const n = parseAmount(text)
  if (!Number.isFinite(n) || n < 0 || (!allowZero && n === 0)) return false
  const digits = currencyDigits(currency)
  return Math.abs(n * 10 ** digits - Math.round(n * 10 ** digits)) < 1e-6
}

export const isWhole = (text: string) => /^\d+$/.test(text.trim())
export const isDay = (value: string) => /^\d{4}-\d{2}-\d{2}$/.test(value)

/** A day (YYYY-MM-DD) as the API's UTC midnight. */
export const toTimestamp = (day: string) => `${day}T00:00:00Z`

/**
 * The last day of a lease that starts on `start` and runs `months` months:
 * the end date is the lease's last day, so 1 Jan 2027 for 12 months ends
 * 31 Dec 2027 (first_invoice_wiring.go leaseTermMonths).
 */
export function defaultEndDate(start: string, months = 12): string {
  const [y, m, d] = start.split('-').map(Number)
  const end = new Date(Date.UTC(y!, m! - 1 + months, d!))
  // 31 Jan + 1 month overflows into March: step back to the month's last day.
  if (end.getUTCDate() !== d) end.setUTCDate(0)
  end.setUTCDate(end.getUTCDate() - 1)
  return end.toISOString().slice(0, 10)
}

/** A day moved by whole days: addDays('2027-01-31', 1) is '2027-02-01'. */
export function addDays(day: string, days: number): string {
  const date = new Date(toTimestamp(day))
  date.setUTCDate(date.getUTCDate() + days)
  return date.toISOString().slice(0, 10)
}

/** The same day a month earlier, clamped: monthBefore('2027-03-31') is '2027-02-28'. */
export function monthBefore(day: string): string {
  const [y, m, d] = day.split('-').map(Number)
  const date = new Date(Date.UTC(y!, m! - 2, 1))
  const last = new Date(Date.UTC(y!, m! - 1, 0)).getUTCDate()
  date.setUTCDate(Math.min(d!, last))
  return date.toISOString().slice(0, 10)
}

/**
 * The days a new lease may have. Its first day: today, later, or up to a month
 * back (paperwork done after the move-in). Its last day: after today, since the
 * backend refuses to activate a lease that has ended (domain Lease.Activate),
 * and after the first day.
 */
export function leaseDateLimits(today: string, start?: string) {
  const earliestStart = monthBefore(today)
  const afterToday = addDays(today, 1)
  const afterStart = start && isDay(start) ? addDays(start, 1) : afterToday
  return { earliestStart, earliestEnd: afterStart > afterToday ? afterStart : afterToday }
}

/** Whole months from the first to the last day, at least 1 (first_invoice_wiring.go leaseTermMonths). */
export function termMonths(start: string, end: string): number {
  const [sy, sm] = start.split('-').map(Number)
  const after = new Date(`${end}T00:00:00Z`)
  after.setUTCDate(after.getUTCDate() + 1)
  const months = (after.getUTCFullYear() - sy!) * 12 + (after.getUTCMonth() + 1 - sm!)
  return Math.max(1, months)
}

const inRange = (text: string, min: number, max: number) =>
  isWhole(text) && Number(text) >= min && Number(text) <= max

/** One special condition per non-empty line. */
export const conditionLines = (text: string) =>
  text
    .split('\n')
    .map((line) => line.trim())
    .filter(Boolean)

/**
 * The extra terms as the API takes them; nothing when all are left as they are.
 * The due day, grace and frequency go both into the billing override and into
 * the lease's terms, which the lease page shows.
 */
function extraTerms(v: LeaseFormValues, currency: string, terms: AgencyTerms = {}) {
  const frequency = v.payment_frequency === 'default' ? undefined : v.payment_frequency
  const basis = v.billing_basis === 'default' ? undefined : v.billing_basis
  const dueDay = v.due_day ? Number(v.due_day) : undefined
  const grace = v.grace_days ? Number(v.grace_days) : undefined
  const conditions = conditionLines(v.special_conditions)

  const profile = {
    ...(frequency ? { frequency } : {}),
    ...(basis ? { basis } : {}),
    ...(dueDay !== undefined ? { due_day: dueDay } : {}),
    ...(grace !== undefined ? { grace_days: grace } : {}),
  }
  const notice = v.notice_days ? Number(v.notice_days) : undefined
  const increase = v.rent_increase ? Math.round(parseAmount(v.rent_increase) * 100) : undefined
  const money = (text: string) => ({ amount: toMinor(text, currency), currency })
  const touched =
    frequency ||
    dueDay !== undefined ||
    grace !== undefined ||
    notice !== undefined ||
    increase !== undefined ||
    conditions.length > 0 ||
    v.late_fee_amount ||
    v.utilities.length > 0 ||
    v.auto_renewal ||
    v.pets_allowed ||
    v.sublet_allowed
  // The server replaces its default terms with these: the rest repeats its
  // defaults (NewDefaultLeaseTerms; late fee and increase are in basis points).
  const leaseTerms: CreateLeasePayload['lease_terms'] = touched
    ? {
        // Left as they are: the agency's own terms, so that ticking one option
        // does not change the billing rhythm or the grace period.
        payment_day: dueDay ?? terms.dueDay ?? 1,
        payment_frequency: frequency ?? terms.frequency ?? 'monthly',
        grace_period_days: grace ?? terms.graceDays ?? 3,
        late_fee_grace_days: grace ?? terms.graceDays ?? 3,
        // The server refuses a percentage together with a fixed amount.
        late_fee_percentage: v.late_fee_amount ? 0 : 200,
        renewable: true,
        renewal_notice_period: 30,
        termination_notice_days: notice ?? 30,
        security_deposit_refundable: true,
        max_occupants: 4,
        auto_renewal: v.auto_renewal,
        pets_allowed: v.pets_allowed,
        smoking_allowed: false,
        sublet_allowed: v.sublet_allowed,
        utilities_included: v.utilities,
        special_conditions: conditions,
        ...(v.late_fee_amount ? { late_fee_amount: money(v.late_fee_amount) } : {}),
        ...(increase !== undefined ? { rent_increase_on_renewal: increase } : {}),
      }
    : undefined
  const petTypes = v.pet_types
    .split(',')
    .map((x) => x.trim())
    .filter(Boolean)
  const spaces = Number(v.parking_spaces || 0)
  const conditionsBody = {
    ...(v.utilities.length ? { utilities_included: v.utilities } : {}),
    ...(v.pets_allowed && v.pet_deposit ? { pet_deposit: money(v.pet_deposit) } : {}),
    ...(v.pets_allowed && v.pet_fee ? { pet_rent_surcharge: money(v.pet_fee) } : {}),
    ...(v.pets_allowed && petTypes.length ? { allowed_pet_types: petTypes } : {}),
    ...(spaces > 0 ? { parking_included: true, parking_spaces: spaces } : {}),
    ...(v.storage ? { storage_included: true } : {}),
  }
  const commission: CreateLeasePayload['commission_override'] =
    v.commission_type === 'percent'
      ? { type: 'percent', rate_percent: parseAmount(v.commission_value) }
      : v.commission_type === 'fixed'
        ? { type: 'fixed', amount: { amount: toMinor(v.commission_value, currency), currency } }
        : undefined

  return {
    profile,
    body: {
      ...(leaseTerms ? { lease_terms: leaseTerms } : {}),
      ...(commission ? { commission_override: commission } : {}),
      ...(v.withholding
        ? { rent_withholding: { from: toTimestamp(v.withholding_from || v.start_date) } }
        : {}),
    },
    conditions: conditionsBody,
  }
}

const recurringFeeRow = z.object({
  name: z.string(),
  amount: z.string(),
  frequency: z.enum(FEE_FREQUENCIES),
  discount: z.boolean(),
})
/** The monthly service charges' fee: its name on the lease, and its code on the first invoice. */
export const CHARGES_NAME = 'Charges locatives'
const CHARGES_CODE = 'recurring_fees'
/** Legalisation is only for a home rented below this (the old app's LEGALIZATION_RENT_CAP). */
export const LEGALISATION_RENT_CAP = 500_000

const oneTimeFeeRow = z.object({
  name: z.string(),
  amount: z.string(),
  discount: z.boolean(),
})
export type RecurringFeeRow = z.infer<typeof recurringFeeRow>
export type OneTimeFeeRow = z.infer<typeof oneTimeFeeRow>

const newRenter = z.object({
  renter_type: z.string().min(1),
  salutation: z.string(),
  registration_number: z.string().max(100, { error: 'leases.form.validation.tooLong' }),
  contact_person_name: z.string().max(200, { error: 'leases.form.validation.tooLong' }),
  legal_form: z.string(),
  address_line1: z.string().max(200, { error: 'leases.form.validation.tooLong' }),
  address_line2: z.string().max(200, { error: 'leases.form.validation.tooLong' }),
  address_locality: z.string().max(100, { error: 'leases.form.validation.tooLong' }),
  address_region: z.string().max(100, { error: 'leases.form.validation.tooLong' }),
  address_postal_code: z.string().max(20, { error: 'leases.form.validation.tooLong' }),
  address_country: z.string(),
  address_kind: z.string(),
  id_type: z.string(),
  id_number: z.string().max(100, { error: 'leases.form.validation.tooLong' }),
  first_name: z.string(),
  last_name: z.string(),
  company_name: z.string(),
  email: z.string(),
  phone: z.string(),
  tax_number: z.string().max(50, { error: 'leases.form.validation.tooLong' }),
})

/** A private individual has no tax number (the backend ignores it). */
const hasTaxNumber = (renterType: string) => renterType !== 'individual'

/** What the schema needs to know besides the values. */
export interface LeaseFormRules {
  currency: string
  /**
   * The agency's deposit, in months of rent. The backend reads a per-lease 0
   * as "inherit", so a lease can't go below the agency's deposit to none.
   */
  defaultDepositMonths: number
  /** Today (YYYY-MM-DD, UTC), for the date limits. */
  today: string
  /**
   * false for a prospect's terms (PUT /prospects/:id/lease-terms): the renter
   * is linked when the prospect is converted, so the form has none.
   */
  requireRenter?: boolean
  /** Editing a lease: its place is fixed, and its own dates stay acceptable. */
  saved?: { start_date: string; end_date: string }
  /**
   * What the country asks of a new renter's tax number (useRenterTaxNumberRule), read
   * at each validation: the rule loads after the form is made.
   */
  renterTaxNumber?: () => { requiredToWithhold: boolean; pattern?: string }
  /** Whether the country asks this kind of new renter for a postal address. */
  renterAsksAddress?: (renterType: string) => boolean
}

const always = { when: () => true }

/**
 * The New Lease form. Mirrors the backend's rules (CreateLease, RentalFee.Validate,
 * FirstPaymentInputs.Validate) so the user sees them before saving.
 */
export function leaseFormSchema(rules: LeaseFormRules) {
  const { currency } = rules
  return z
    .object({
      engagement_id: z.string(),
      property_id: z.string(),
      unit_id: z.string(),
      /** A lease with no renter yet. */
      save_draft: z.boolean(),
      send_portal_invite: z.boolean(),
      parties: z.array(
        z.object({
          renter_id: z.string().min(1, { error: 'leases.form.validation.partyRequired' }),
          role: z.enum(PARTY_ROLES),
        }),
      ),
      withholding_from: z
        .string()
        .refine((v) => !v || isDay(v), { error: 'leases.form.validation.dateInvalid' }),
      // Additional terms: blank or off leaves the server's default.
      auto_renewal: z.boolean(),
      notice_days: z.string(),
      rent_increase: z
        .string()
        .refine((v) => !v || (parseAmount(v) >= 0 && parseAmount(v) <= 100), {
          error: 'leases.form.validation.percent',
        }),
      late_fee_amount: z.string().refine((v) => !v || isAmount(v, currency, true), {
        error: 'leases.form.validation.amountInvalid',
      }),
      utilities: z.array(z.string()),
      pets_allowed: z.boolean(),
      pet_deposit: z.string().refine((v) => !v || isAmount(v, currency, true), {
        error: 'leases.form.validation.amountInvalid',
      }),
      pet_fee: z.string().refine((v) => !v || isAmount(v, currency, true), {
        error: 'leases.form.validation.amountInvalid',
      }),
      pet_types: z.string().max(200, { error: 'leases.form.validation.tooLong' }),
      sublet_allowed: z.boolean(),
      parking_spaces: z
        .string()
        .refine((v) => !v || inRange(v, 0, 50), { error: 'leases.form.validation.parking' }),
      storage: z.boolean(),
      renter_mode: z.enum(['existing', 'new', 'prospect']),
      prospect_id: z.string(),
      renter_id: z.string(),
      new_renter: newRenter,
      start_date: z
        .string()
        .min(1, { error: 'leases.form.validation.startRequired' })
        .refine((v) => !v || isDay(v), { error: 'leases.form.validation.dateInvalid' }),
      end_date: z
        .string()
        .min(1, { error: 'leases.form.validation.endRequired' })
        .refine((v) => !v || isDay(v), { error: 'leases.form.validation.dateInvalid' }),
      lease_type: z.enum(LEASE_TYPES),
      monthly_rent: z
        .string()
        .min(1, { error: 'leases.form.validation.rentRequired' })
        .refine((v) => !v || isAmount(v, currency), {
          error: 'leases.form.validation.amountInvalid',
        }),
      monthly_charges: z.string().refine((v) => !v || isAmount(v, currency, true), {
        error: 'leases.form.validation.amountInvalid',
      }),
      /** How a home's lease is made official, where the country has the choice. */
      composition_choice: z.enum(['enregistrement', 'legalisation']),
      deposit_months: z.string(),
      prepaid_months: z.string(),
      /** 'default': the agency's default holder (the field is left out). */
      deposit_custody: z.enum(['default', ...NEW_LEASE_CUSTODIES]),
      recurring_fees: z.array(recurringFeeRow),
      one_time_fees: z.array(oneTimeFeeRow),
      /** Catalog fees charged per unit (stamp duty pages), by fee code. */
      fee_quantities: z.record(z.string(), z.string().optional()),
      /** Catalog fees whose amount is set per lease (key money), by fee code. */
      fee_amounts: z.record(z.string(), z.string().optional()),
      // Extra terms: blank or 'default' leaves the agency's rule (New Lease only).
      payment_frequency: z.enum(['default', ...PAYMENT_FREQUENCIES]),
      billing_basis: z.enum(['default', 'advance', 'arrears']),
      due_day: z
        .string()
        .refine((v) => !v || inRange(v, 1, 28), { error: 'leases.form.validation.dueDay' }),
      grace_days: z
        .string()
        .refine((v) => !v || inRange(v, 0, 31), { error: 'leases.form.validation.grace' }),
      commission_type: z.enum(['default', 'percent', 'fixed']),
      commission_value: z.string(),
      special_conditions: z
        .string()
        .refine(
          (v) => conditionLines(v).length <= 20 && conditionLines(v).every((c) => c.length <= 500),
          { error: 'leases.form.validation.conditions' },
        ),
      withholding: z.boolean(),
    })
    .superRefine((v, ctx) => {
      const issue = (path: (string | number)[], message: string) =>
        ctx.addIssue({ code: 'custom', path, message })

      if (!rules.saved) {
        if (!v.engagement_id) issue(['engagement_id'], 'leases.form.validation.propertyRequired')
        if (!v.unit_id) issue(['unit_id'], 'leases.form.validation.unitRequired')
      }

      if (v.commission_type === 'percent') {
        const rate = parseAmount(v.commission_value)
        if (!(rate >= 0 && rate <= 100))
          issue(['commission_value'], 'leases.form.validation.percent')
      } else if (v.commission_type === 'fixed' && !isAmount(v.commission_value, currency, true)) {
        issue(['commission_value'], 'leases.form.validation.amountInvalid')
      }

      if (rules.requireRenter === false || v.save_draft) {
        // No renter on this form.
      } else if (v.renter_mode === 'prospect') {
        if (!v.prospect_id) issue(['prospect_id'], 'leases.form.validation.prospectRequired')
      } else if (v.renter_mode === 'existing') {
        if (!v.renter_id) issue(['renter_id'], 'leases.form.validation.renterRequired')
      } else {
        const r = v.new_renter
        if (!isPersonType(r.renter_type)) {
          if (!r.company_name.trim())
            issue(['new_renter', 'company_name'], 'leases.form.validation.companyRequired')
        } else {
          if (!r.first_name.trim())
            issue(['new_renter', 'first_name'], 'leases.form.validation.firstNameRequired')
          if (!r.last_name.trim())
            issue(['new_renter', 'last_name'], 'leases.form.validation.lastNameRequired')
        }
        if (!r.email.trim()) issue(['new_renter', 'email'], 'leases.form.validation.emailRequired')
        else if (!z.email().safeParse(r.email.trim()).success)
          issue(['new_renter', 'email'], 'leases.form.validation.emailInvalid')
        if (!r.phone.trim()) issue(['new_renter', 'phone'], 'leases.form.validation.phoneRequired')
        else {
          const problem = phoneError(r.phone)
          if (problem) issue(['new_renter', 'phone'], problem)
        }
        // Optional, but once something is entered the street and the city are needed.
        if (rules.renterAsksAddress?.(r.renter_type) && ADDRESS_KEYS.some((key) => r[key].trim())) {
          for (const key of ['address_line1', 'address_locality'] as const)
            if (!r[key].trim())
              issue(['new_renter', key], 'leases.form.validation.addressIncomplete')
        }
        // The country wants it before the renter withholds (rental.lease.withholding_needs_tax_number).
        const tax = rules.renterTaxNumber?.()
        if (hasTaxNumber(r.renter_type)) {
          if (!r.tax_number.trim()) {
            if (v.withholding && tax?.requiredToWithhold)
              issue(['new_renter', 'tax_number'], 'leases.form.validation.taxNumberRequired')
          } else if (!matchesPattern(r.tax_number, tax?.pattern)) {
            issue(['new_renter', 'tax_number'], 'leases.form.validation.taxNumberInvalid')
          }
        }
      }

      const limits = leaseDateLimits(rules.today)
      if (
        isDay(v.start_date) &&
        v.start_date < limits.earliestStart &&
        v.start_date !== rules.saved?.start_date
      )
        issue(['start_date'], 'leases.form.validation.startTooEarly')
      if (isDay(v.start_date) && isDay(v.end_date) && v.end_date <= v.start_date)
        issue(['end_date'], 'leases.form.validation.endBeforeStart')
      else if (
        isDay(v.end_date) &&
        v.end_date <= rules.today &&
        v.end_date !== rules.saved?.end_date
      )
        issue(['end_date'], 'leases.form.validation.endPast')

      const floor = rules.defaultDepositMonths > 0 ? 1 : 0
      if (!isWhole(v.deposit_months))
        issue(['deposit_months'], 'leases.form.validation.monthsInvalid')
      else if (Number(v.deposit_months) < floor)
        issue(['deposit_months'], 'leases.form.validation.depositAtLeastOne')
      else if (Number(v.deposit_months) > MAX_MONTHS)
        issue(['deposit_months'], 'leases.form.validation.monthsTooMany')

      if (!isWhole(v.prepaid_months))
        issue(['prepaid_months'], 'leases.form.validation.monthsInvalid')
      else if (Number(v.prepaid_months) > MAX_MONTHS)
        issue(['prepaid_months'], 'leases.form.validation.monthsTooMany')

      v.recurring_fees.forEach((fee, i) => {
        if (!fee.name.trim())
          issue(['recurring_fees', i, 'name'], 'leases.form.validation.feeNameRequired')
        if (!isAmount(fee.amount, currency))
          issue(['recurring_fees', i, 'amount'], 'leases.form.validation.amountInvalid')
      })
      v.one_time_fees.forEach((fee, i) => {
        if (!fee.name.trim())
          issue(['one_time_fees', i, 'name'], 'leases.form.validation.feeNameRequired')
        if (!isAmount(fee.amount, currency))
          issue(['one_time_fees', i, 'amount'], 'leases.form.validation.amountInvalid')
      })
      for (const [code, text] of Object.entries(v.fee_quantities)) {
        if (text && text.trim() !== '' && !isWhole(text))
          issue(['fee_quantities', code], 'leases.form.validation.quantityInvalid')
      }
      for (const [code, text] of Object.entries(v.fee_amounts)) {
        if (text && text.trim() !== '' && !isAmount(text, currency, true))
          issue(['fee_amounts', code], 'leases.form.validation.amountInvalid')
      }
    }, always)
}

export type LeaseFormValues = z.infer<ReturnType<typeof leaseFormSchema>>

export function emptyLeaseForm(): LeaseFormValues {
  return {
    engagement_id: '',
    property_id: '',
    unit_id: '',
    renter_mode: 'existing',
    prospect_id: '',
    save_draft: false,
    send_portal_invite: false,
    parties: [],
    withholding_from: '',
    auto_renewal: false,
    notice_days: '',
    rent_increase: '',
    late_fee_amount: '',
    utilities: [],
    pets_allowed: false,
    pet_deposit: '',
    pet_fee: '',
    pet_types: '',
    sublet_allowed: false,
    parking_spaces: '',
    storage: false,
    renter_id: '',
    new_renter: {
      renter_type: 'individual',
      salutation: '',
      registration_number: '',
      contact_person_name: '',
      legal_form: '',
      address_line1: '',
      address_line2: '',
      address_locality: '',
      address_region: '',
      address_postal_code: '',
      address_country: '',
      address_kind: '',
      id_type: '',
      id_number: '',
      first_name: '',
      last_name: '',
      company_name: '',
      email: '',
      phone: '',
      tax_number: '',
    },
    start_date: '',
    end_date: '',
    lease_type: 'residential',
    monthly_rent: '',
    monthly_charges: '',
    composition_choice: 'enregistrement',
    deposit_months: '',
    prepaid_months: '',
    deposit_custody: 'default',
    recurring_fees: [],
    one_time_fees: [],
    fee_quantities: {},
    fee_amounts: {},
    payment_frequency: 'default',
    billing_basis: 'default',
    due_day: '',
    grace_days: '',
    commission_type: 'default',
    commission_value: '',
    special_conditions: '',
    withholding: false,
  }
}

/** The agency's payment terms (GET /settings/financial/effective), for what the form leaves as it is. */
export interface AgencyTerms {
  frequency?: PaymentFrequency
  dueDay?: number
  graceDays?: number
}

/** The payment terms of GET /settings/financial/effective, as the form's fallback. */
export function agencyTermsFrom(data?: ApiFinancialDefaults | null): AgencyTerms | undefined {
  const effective = data?.payment_profile?.effective
  if (!effective) return undefined
  const frequency = (PAYMENT_FREQUENCIES as readonly string[]).includes(effective.frequency ?? '')
    ? (effective.frequency as PaymentFrequency)
    : undefined
  return { frequency, dueDay: effective.due_day, graceDays: effective.grace_days }
}

/** The agency's first-payment defaults, from the rules-only preview, and its payment terms. */
export interface FirstPaymentDefaults {
  depositMonths: number
  prepaidMonths: number
  terms?: AgencyTerms
  /** The postal address the country asks of a new renter. */
  renterAddress?: RenterAddressRule
}

export interface RenterAddressRule {
  asks: (renterType: string) => boolean
  /** The agency's own country: an address there carries no country or region. */
  country: string
}

/** Filled entries of a code → text map, as numbers (minor units for amounts). */
function codeMap(
  map: Record<string, string | undefined>,
  toNumber: (text: string) => number,
): Record<string, number> | undefined {
  const out: Record<string, number> = {}
  for (const [code, text] of Object.entries(map)) {
    if (!text || text.trim() === '') continue
    const n = toNumber(text)
    if (Number.isFinite(n)) out[code] = n
  }
  return Object.keys(out).length > 0 ? out : undefined
}

const wholeMonths = (text: string) => (isWhole(text) ? Number(text) : undefined)

const legalised = (v: LeaseFormValues) =>
  v.lease_type === 'residential' && v.composition_choice === 'legalisation'
const chargesMinor = (v: LeaseFormValues, currency: string) =>
  v.monthly_charges && isAmount(v.monthly_charges, currency, true)
    ? toMinor(v.monthly_charges, currency)
    : 0

/** The preview's query for what the form holds now (fields still invalid are left out). */
export function toPreviewInput(v: LeaseFormValues, currency: string): FirstInvoicePreviewInput {
  const rent = isAmount(v.monthly_rent, currency) ? toMinor(v.monthly_rent, currency) : undefined
  const term =
    isDay(v.start_date) && isDay(v.end_date) && v.end_date > v.start_date
      ? termMonths(v.start_date, v.end_date)
      : undefined
  const customLines = v.one_time_fees
    .filter((fee) => fee.name.trim() && isAmount(fee.amount, currency))
    .map((fee) => ({
      label: fee.name.trim(),
      amount: toMinor(fee.amount, currency),
      discount: fee.discount,
    }))
  const charges = chargesMinor(v, currency)
  const amounts = codeMap(v.fee_amounts, (t) =>
    isAmount(t, currency, true) ? toMinor(t, currency) : Number.NaN,
  )
  return {
    rent,
    currency,
    leaseType: v.lease_type,
    // Always sent for a home: the registration fee's rule needs 'enregistrement' named.
    ...(v.lease_type === 'residential' ? { compositionChoice: v.composition_choice } : {}),
    termMonths: term,
    depositMonths: wholeMonths(v.deposit_months),
    prepaidMonths: wholeMonths(v.prepaid_months),
    feeQuantities: codeMap(v.fee_quantities, (t) => (isWhole(t) ? Number(t) : Number.NaN)),
    feeAmounts: charges ? { ...amounts, [CHARGES_CODE]: charges } : amounts,
    customLines,
  }
}

export function toNewRenter(
  r: LeaseFormValues['new_renter'],
  address?: RenterAddressRule,
): NewRenterPayload {
  const company = !isPersonType(r.renter_type)
  const postal = address?.asks(r.renter_type) ? postalAddressPayload(r, address.country) : undefined
  return {
    renter_type: r.renter_type,
    ...(company && r.legal_form ? { legal_form: r.legal_form } : {}),
    ...(postal?.fields ? { postal_address: { fields: postal.fields } } : {}),
    first_name: company ? '' : r.first_name.trim(),
    last_name: company ? '' : r.last_name.trim(),
    ...(company ? { company_name: r.company_name.trim() } : {}),
    ...(r.salutation ? { salutation: r.salutation } : {}),
    ...(company && r.registration_number.trim()
      ? { registration_number: r.registration_number.trim() }
      : {}),
    ...(company && r.contact_person_name.trim()
      ? { contact_person_name: r.contact_person_name.trim() }
      : {}),
    ...(r.id_type ? { id_type: r.id_type } : {}),
    ...(r.id_number.trim() ? { id_number: r.id_number.trim() } : {}),
    ...(hasTaxNumber(r.renter_type) && r.tax_number.trim()
      ? { tax_number: r.tax_number.trim().toUpperCase() }
      : {}),
    email: r.email.trim(),
    phone: r.phone.trim(),
  }
}

/**
 * The POST /leases body. The deposit is `months × rent`: the first invoice
 * bills the deposit from the months (first_invoice_generator.go), so the
 * amount on the lease must say the same. The months are sent only when they
 * differ from the agency's; lease_terms is not sent (it would replace the
 * agency's terms).
 */
export function toCreateLeasePayload(
  v: LeaseFormValues,
  currency: string,
  defaults: FirstPaymentDefaults,
  withRenter = true,
): CreateLeasePayload {
  const rent = toMinor(v.monthly_rent, currency)
  const depositMonths = Number(v.deposit_months)
  const prepaidMonths = Number(v.prepaid_months)

  const recurring: RentalFeePayload[] = v.recurring_fees.map((fee) => ({
    name: fee.name.trim(),
    amount: { amount: toMinor(fee.amount, currency), currency },
    fee_type: 'recurring',
    frequency: fee.frequency,
    refundable: false,
    mandatory: true,
    tax_exempt: false,
    ...(fee.discount ? { discount: true } : {}),
  }))
  // Billed every month with the rent; the prepaid months go on the first invoice.
  const charges = chargesMinor(v, currency)
  if (charges > 0)
    recurring.unshift({
      name: CHARGES_NAME,
      amount: { amount: charges, currency },
      fee_type: 'recurring',
      frequency: 'monthly',
      refundable: false,
      mandatory: true,
      tax_exempt: false,
    })
  const oneTime: RentalFeePayload[] = v.one_time_fees.map((fee) => ({
    name: fee.name.trim(),
    amount: { amount: toMinor(fee.amount, currency), currency },
    fee_type: 'one_time',
    refundable: false,
    mandatory: true,
    tax_exempt: false,
    ...(fee.discount ? { discount: true } : {}),
  }))

  const firstPayment: { deposit_months?: number; prepaid_rent_months?: number } = {}
  if (depositMonths !== defaults.depositMonths) firstPayment.deposit_months = depositMonths
  if (prepaidMonths !== defaults.prepaidMonths) firstPayment.prepaid_rent_months = prepaidMonths
  const feeQuantities = codeMap(v.fee_quantities, Number)
  const catalogAmounts = codeMap(v.fee_amounts, (t) => toMinor(t, currency))
  const feeAmounts = charges ? { ...catalogAmounts, [CHARGES_CODE]: charges } : catalogAmounts

  const extra = extraTerms(v, currency, defaults.terms)
  const paymentProfile = {
    ...extra.profile,
    ...(Object.keys(firstPayment).length > 0 ? { first_payment: firstPayment } : {}),
  }

  const settings: CreateLeasePayload['settings'] = {
    ...(Object.keys(paymentProfile).length > 0 ? { payment_profile: paymentProfile } : {}),
    ...(feeQuantities || feeAmounts
      ? {
          first_payment: {
            ...(feeQuantities ? { fee_quantities: feeQuantities } : {}),
            ...(feeAmounts ? { fee_amounts: feeAmounts } : {}),
          },
        }
      : {}),
  }

  return {
    property_id: v.property_id,
    unit_id: v.unit_id,
    engagement_id: v.engagement_id,
    ...(!withRenter || v.save_draft
      ? {}
      : v.renter_mode === 'existing'
        ? { renter_id: v.renter_id }
        : v.renter_mode === 'prospect'
          ? { prospect_id: v.prospect_id }
          : { new_renter: toNewRenter(v.new_renter, defaults.renterAddress) }),
    monthly_rent: { amount: rent, currency },
    security_deposit: { amount: rent * depositMonths, currency },
    ...(v.deposit_custody !== 'default' && depositMonths > 0
      ? { deposit_custody: v.deposit_custody }
      : {}),
    start_date: toTimestamp(v.start_date),
    end_date: toTimestamp(v.end_date),
    lease_type: v.lease_type as LeaseType,
    ...(legalised(v) ? { composition_choice: 'legalisation' as const } : {}),
    ...(recurring.length > 0 || oneTime.length > 0 || Object.keys(extra.conditions).length > 0
      ? {
          rental_conditions: {
            ...extra.conditions,
            ...(recurring.length > 0 || oneTime.length > 0
              ? { fees: { one_time_fees: oneTime, recurring_fees: recurring } }
              : {}),
          },
        }
      : {}),
    ...(Object.keys(settings).length > 0 ? { settings } : {}),
    ...extra.body,
  }
}

/** The saved terms behind the schedule, special conditions and additional terms. */
function savedTerms(lease: ApiLease, currency: string): Partial<LeaseFormValues> {
  const terms = lease.lease_terms
  const conditions = lease.rental_conditions
  const profile = lease.settings?.payment_profile
  const money = (value?: { amount: number } | null) =>
    value && value.amount > 0 ? fromMinor(value.amount, currency) : ''
  const oneOf = <T extends string>(list: readonly T[], value: unknown): T | 'default' =>
    (list as readonly unknown[]).includes(value) ? (value as T) : 'default'
  const notice = String(terms?.termination_notice_days ?? '')
  const increase = terms?.rent_increase_on_renewal
  return {
    payment_frequency: oneOf(PAYMENT_FREQUENCIES, profile?.frequency),
    billing_basis: oneOf(['advance', 'arrears'] as const, profile?.basis),
    due_day: profile?.due_day ? String(profile.due_day) : '',
    grace_days: profile?.grace_days !== undefined ? String(profile.grace_days) : '',
    special_conditions: (terms?.special_conditions ?? []).join('\n'),
    notice_days: (NOTICE_DAYS as readonly string[]).includes(notice) ? notice : '',
    rent_increase: increase ? String(increase / 100) : '',
    late_fee_amount: money(terms?.late_fee_amount),
    utilities: terms?.utilities_included ?? [],
    auto_renewal: !!terms?.auto_renewal,
    pets_allowed: !!terms?.pets_allowed,
    sublet_allowed: !!terms?.sublet_allowed,
    pet_deposit: money(conditions?.pet_deposit),
    pet_fee: money(conditions?.pet_rent_surcharge),
    pet_types: (conditions?.allowed_pet_types ?? []).join(', '),
    parking_spaces: conditions?.parking_spaces ? String(conditions.parking_spaces) : '',
    storage: !!conditions?.storage_included,
  }
}

/**
 * Saving a prospect's terms again (PUT /prospects/:id/lease-terms) replaces the
 * lease's terms, conditions and billing overrides as a whole: what the form
 * shows is laid over what is saved, so what it doesn't show is kept and what
 * was emptied is removed. The commission is not sent back by the server, so it
 * is only sent when chosen again.
 */
export function keepSavedTerms(
  payload: CreateLeasePayload,
  v: LeaseFormValues,
  currency: string,
  lease: ApiLease,
): CreateLeasePayload {
  const terms = lease.lease_terms ?? undefined
  const saved = lease.settings
  const extra = extraTerms(v, currency)

  let leaseTerms: Record<string, unknown> | undefined = payload.lease_terms
  if (terms) {
    const dueDay = v.due_day ? Number(v.due_day) : undefined
    const grace = v.grace_days ? Number(v.grace_days) : undefined
    const next: Record<string, unknown> = {
      ...terms,
      ...(v.payment_frequency !== 'default' ? { payment_frequency: v.payment_frequency } : {}),
      ...(dueDay !== undefined ? { payment_day: dueDay } : {}),
      ...(grace !== undefined ? { grace_period_days: grace, late_fee_grace_days: grace } : {}),
      ...(v.notice_days ? { termination_notice_days: Number(v.notice_days) } : {}),
      auto_renewal: v.auto_renewal,
      pets_allowed: v.pets_allowed,
      sublet_allowed: v.sublet_allowed,
      utilities_included: v.utilities,
      special_conditions: conditionLines(v.special_conditions),
    }
    delete next.late_fee_amount
    delete next.rent_increase_on_renewal
    if (v.late_fee_amount) {
      next.late_fee_amount = { amount: toMinor(v.late_fee_amount, currency), currency }
      next.late_fee_percentage = 0
    } else if (terms.late_fee_amount && terms.late_fee_amount.amount > 0) {
      next.late_fee_percentage = 200
    }
    if (v.rent_increase)
      next.rent_increase_on_renewal = Math.round(parseAmount(v.rent_increase) * 100)
    leaseTerms = next
  }

  const conditions: Record<string, unknown> = { ...lease.rental_conditions }
  for (const key of [
    'utilities_included',
    'pet_deposit',
    'pet_rent_surcharge',
    'allowed_pet_types',
    'parking_included',
    'parking_spaces',
    'storage_included',
  ])
    delete conditions[key]
  Object.assign(conditions, extra.conditions, {
    fees: {
      ...lease.rental_conditions?.fees,
      one_time_fees: payload.rental_conditions?.fees?.one_time_fees ?? [],
      recurring_fees: payload.rental_conditions?.fees?.recurring_fees ?? [],
    },
  })

  // Billing overrides the form doesn't show (fee codes, lead time…) stay.
  const profile: Record<string, unknown> = { ...saved?.payment_profile }
  for (const key of ['basis', 'frequency', 'due_day', 'grace_days', 'first_payment'])
    delete profile[key]
  const chosen = payload.settings?.payment_profile
  const feeCodes = saved?.payment_profile?.first_payment?.fee_codes
  const months = {
    ...chosen?.first_payment,
    ...(feeCodes?.length ? { fee_codes: feeCodes } : {}),
  }
  Object.assign(profile, chosen)
  if (Object.keys(months).length > 0) profile.first_payment = months
  const firstPayment: Record<string, unknown> = { ...saved?.first_payment }
  delete firstPayment.fee_quantities
  delete firstPayment.fee_amounts
  Object.assign(firstPayment, payload.settings?.first_payment)

  return {
    ...payload,
    ...(leaseTerms ? { lease_terms: leaseTerms as CreateLeasePayload['lease_terms'] } : {}),
    rental_conditions: conditions as CreateLeasePayload['rental_conditions'],
    // Always sent: an empty one clears the overrides that were removed.
    settings: {
      ...(Object.keys(profile).length > 0 ? { payment_profile: profile } : {}),
      ...(Object.keys(firstPayment).length > 0 ? { first_payment: firstPayment } : {}),
    } as CreateLeasePayload['settings'],
  }
}

/**
 * A prospect's draft lease back in the form, to go on negotiating it. Months
 * not overridden on the lease come from deposit ÷ rent and the agency's
 * defaults.
 */
export function leaseToFormValues(
  lease: ApiLease,
  currency: string,
  defaults: FirstPaymentDefaults,
): LeaseFormValues {
  const rent = lease.monthly_rent.amount
  const deposit = lease.security_deposit?.amount ?? 0
  const months = rent > 0 && deposit % rent === 0 ? deposit / rent : defaults.depositMonths
  const fees = lease.rental_conditions?.fees
  const overridden = lease.settings?.payment_profile?.first_payment
  const choices = lease.settings?.first_payment
  const prepaid = overridden?.prepaid_rent_months
  // The service charges have their own field, not a fee row.
  const charges = fees?.recurring_fees?.find((fee) => fee.name === CHARGES_NAME && !fee.discount)
  return {
    ...emptyLeaseForm(),
    ...savedTerms(lease, currency),
    fee_quantities: Object.fromEntries(
      Object.entries(choices?.fee_quantities ?? {}).map(([code, n]) => [code, String(n)]),
    ),
    // The service charges' amount is read from its recurring fee, above.
    fee_amounts: Object.fromEntries(
      Object.entries(choices?.fee_amounts ?? {})
        .filter(([code]) => code !== CHARGES_CODE)
        .map(([code, n]) => [code, fromMinor(n, currency)]),
    ),
    engagement_id: lease.engagement_id ?? '',
    property_id: lease.property_id,
    unit_id: lease.unit_id ?? '',
    start_date: lease.start_date.slice(0, 10),
    end_date: lease.end_date.slice(0, 10),
    lease_type: (LEASE_TYPES as readonly string[]).includes(lease.lease_type ?? '')
      ? (lease.lease_type as LeaseType)
      : 'residential',
    monthly_rent: fromMinor(rent, currency),
    deposit_months: String(overridden?.deposit_months || months),
    prepaid_months: String(prepaid ?? defaults.prepaidMonths),
    deposit_custody: (NEW_LEASE_CUSTODIES as readonly string[]).includes(
      lease.deposit_custody ?? '',
    )
      ? (lease.deposit_custody as LeaseFormValues['deposit_custody'])
      : 'default',
    monthly_charges: charges ? fromMinor(charges.amount.amount, currency) : '',
    composition_choice:
      lease.first_payment_composition_choice === 'legalisation' ? 'legalisation' : 'enregistrement',
    recurring_fees: (fees?.recurring_fees ?? [])
      .filter((fee) => fee !== charges)
      .map((fee) => ({
        discount: !!fee.discount,
        name: fee.name,
        amount: fromMinor(fee.amount.amount, currency),
        frequency: (FEE_FREQUENCIES as readonly string[]).includes(fee.frequency ?? '')
          ? (fee.frequency as RecurringFeeRow['frequency'])
          : 'monthly',
      })),
    one_time_fees: (fees?.one_time_fees ?? []).map((fee) => ({
      name: fee.name,
      amount: fromMinor(fee.amount.amount, currency),
      discount: !!fee.discount,
    })),
  }
}

/** The lease type a unit's space suggests (lease_rent_withholding.go leaseTypeForSpace). */
const COMMERCIAL_SPACES = new Set(['commercial', 'office', 'retail', 'warehouse'])
export function suggestedLeaseType(unitType: string | undefined): LeaseType {
  return unitType && COMMERCIAL_SPACES.has(unitType) ? 'commercial' : 'residential'
}
