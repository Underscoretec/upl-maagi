import { z } from 'zod'

import { currencyDigits, fromMinorUnits as fromMinor } from '@/features/properties/create/units'
import {
  FEE_FREQUENCIES,
  LEASE_TYPES,
  NEW_LEASE_CUSTODIES,
  type ApiLease,
  type CreateLeasePayload,
  type FirstInvoicePreviewInput,
  type LeaseType,
  type NewRenterPayload,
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

const recurringFeeRow = z.object({
  name: z.string(),
  amount: z.string(),
  frequency: z.enum(FEE_FREQUENCIES),
})
const oneTimeFeeRow = z.object({
  name: z.string(),
  amount: z.string(),
  discount: z.boolean(),
})
export type RecurringFeeRow = z.infer<typeof recurringFeeRow>
export type OneTimeFeeRow = z.infer<typeof oneTimeFeeRow>

const newRenter = z.object({
  renter_type: z.enum(['individual', 'company']),
  first_name: z.string(),
  last_name: z.string(),
  company_name: z.string(),
  email: z.string(),
  phone: z.string(),
})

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
      engagement_id: z.string().min(1, { error: 'leases.form.validation.propertyRequired' }),
      property_id: z.string(),
      unit_id: z.string().min(1, { error: 'leases.form.validation.unitRequired' }),
      renter_mode: z.enum(['existing', 'new']),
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
    })
    .superRefine((v, ctx) => {
      const issue = (path: (string | number)[], message: string) =>
        ctx.addIssue({ code: 'custom', path, message })

      if (rules.requireRenter === false) {
        // No renter on this form.
      } else if (v.renter_mode === 'existing') {
        if (!v.renter_id) issue(['renter_id'], 'leases.form.validation.renterRequired')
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
        if (!r.email.trim()) issue(['new_renter', 'email'], 'leases.form.validation.emailRequired')
        else if (!z.email().safeParse(r.email.trim()).success)
          issue(['new_renter', 'email'], 'leases.form.validation.emailInvalid')
        if (!r.phone.trim()) issue(['new_renter', 'phone'], 'leases.form.validation.phoneRequired')
      }

      const limits = leaseDateLimits(rules.today)
      if (isDay(v.start_date) && v.start_date < limits.earliestStart)
        issue(['start_date'], 'leases.form.validation.startTooEarly')
      if (isDay(v.start_date) && isDay(v.end_date) && v.end_date <= v.start_date)
        issue(['end_date'], 'leases.form.validation.endBeforeStart')
      else if (isDay(v.end_date) && v.end_date <= rules.today)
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
    renter_id: '',
    new_renter: {
      renter_type: 'individual',
      first_name: '',
      last_name: '',
      company_name: '',
      email: '',
      phone: '',
    },
    start_date: '',
    end_date: '',
    lease_type: 'residential',
    monthly_rent: '',
    deposit_months: '',
    prepaid_months: '',
    deposit_custody: 'default',
    recurring_fees: [],
    one_time_fees: [],
    fee_quantities: {},
    fee_amounts: {},
  }
}

/** The agency's first-payment defaults, from the rules-only preview. */
export interface FirstPaymentDefaults {
  depositMonths: number
  prepaidMonths: number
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
  return {
    rent,
    currency,
    leaseType: v.lease_type,
    termMonths: term,
    depositMonths: wholeMonths(v.deposit_months),
    prepaidMonths: wholeMonths(v.prepaid_months),
    feeQuantities: codeMap(v.fee_quantities, (t) => (isWhole(t) ? Number(t) : Number.NaN)),
    feeAmounts: codeMap(v.fee_amounts, (t) =>
      isAmount(t, currency, true) ? toMinor(t, currency) : Number.NaN,
    ),
    customLines,
  }
}

function toNewRenter(r: LeaseFormValues['new_renter']): NewRenterPayload {
  const company = r.renter_type === 'company'
  return {
    renter_type: r.renter_type,
    first_name: company ? '' : r.first_name.trim(),
    last_name: company ? '' : r.last_name.trim(),
    ...(company ? { company_name: r.company_name.trim() } : {}),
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
  }))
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
  const feeAmounts = codeMap(v.fee_amounts, (t) => toMinor(t, currency))

  const settings: CreateLeasePayload['settings'] = {
    ...(Object.keys(firstPayment).length > 0
      ? { payment_profile: { first_payment: firstPayment } }
      : {}),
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
    ...(!withRenter
      ? {}
      : v.renter_mode === 'existing'
        ? { renter_id: v.renter_id }
        : { new_renter: toNewRenter(v.new_renter) }),
    monthly_rent: { amount: rent, currency },
    security_deposit: { amount: rent * depositMonths, currency },
    ...(v.deposit_custody !== 'default' && depositMonths > 0
      ? { deposit_custody: v.deposit_custody }
      : {}),
    start_date: toTimestamp(v.start_date),
    end_date: toTimestamp(v.end_date),
    lease_type: v.lease_type as LeaseType,
    ...(recurring.length > 0 || oneTime.length > 0
      ? { rental_conditions: { fees: { one_time_fees: oneTime, recurring_fees: recurring } } }
      : {}),
    ...(Object.keys(settings).length > 0 ? { settings } : {}),
  }
}

/**
 * A prospect's draft lease back in the form, to go on negotiating it. The
 * deposit months come from deposit ÷ rent; the advance and the per-lease
 * catalog choices are not sent back by GET /leases/:id, so they start from
 * the agency's defaults again.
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
  return {
    ...emptyLeaseForm(),
    engagement_id: lease.engagement_id ?? '',
    property_id: lease.property_id,
    unit_id: lease.unit_id ?? '',
    start_date: lease.start_date.slice(0, 10),
    end_date: lease.end_date.slice(0, 10),
    lease_type: (LEASE_TYPES as readonly string[]).includes(lease.lease_type ?? '')
      ? (lease.lease_type as LeaseType)
      : 'residential',
    monthly_rent: fromMinor(rent, currency),
    deposit_months: String(months),
    prepaid_months: String(defaults.prepaidMonths),
    deposit_custody: (NEW_LEASE_CUSTODIES as readonly string[]).includes(
      lease.deposit_custody ?? '',
    )
      ? (lease.deposit_custody as LeaseFormValues['deposit_custody'])
      : 'default',
    recurring_fees: (fees?.recurring_fees ?? []).map((fee) => ({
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
