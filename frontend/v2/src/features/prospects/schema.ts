import { z } from 'zod'

import { parseAmount, toMinor, toTimestamp } from '@/features/leases/create/schema'
import { currencyDigits } from '@/features/properties/create/units'
import { phoneError } from '@/lib/phone'
import { toDay } from './display'
import {
  EMPLOYMENT_STATUSES,
  ENGAGEMENT_TYPES,
  PROSPECT_SOURCES,
  REFERENCE_RELATIONSHIPS,
  SALUTATIONS,
  VETTING_TYPES,
  type ApiProspect,
  type SubmitApplicationPayload,
  type CreateProspectPayload,
  type UpdateProspectPayload,
} from './types'

// Messages are i18n keys; FormMessage translates them.

/** Empty, or an amount above zero with no more decimals than the currency has. */
function isBudget(text: string | undefined, currency: string): boolean {
  if (!text?.trim()) return true
  const n = parseAmount(text)
  if (!Number.isFinite(n) || n <= 0) return false
  const digits = currencyDigits(currency)
  return Math.abs(n * 10 ** digits - Math.round(n * 10 ** digits)) < 1e-6
}

const always = { when: () => true }

/**
 * The prospect form (new and edit). Mirrors CreateProspectRequest's rules.
 * The move-in date is today or later. Editing, a saved date may stay as it is
 * (even if it has passed) but can't be emptied: PUT /prospects/:id treats an
 * absent date as "unchanged" (backend request #30), so emptying it would look
 * saved when it was not.
 */
export function prospectFormSchema(
  currency: string,
  opts: { today: string; savedMoveDate?: string },
) {
  return z
    .object({
      salutation: z.union([z.literal('none'), z.enum(SALUTATIONS)]),
      first_name: z
        .string()
        .trim()
        .min(1, { error: 'prospects.validation.firstNameRequired' })
        .max(100, { error: 'prospects.validation.tooLong' }),
      last_name: z
        .string()
        .trim()
        .min(1, { error: 'prospects.validation.lastNameRequired' })
        .max(100, { error: 'prospects.validation.tooLong' }),
      email: z
        .string()
        .trim()
        .min(1, { error: 'prospects.validation.emailRequired' })
        .pipe(z.email({ error: 'prospects.validation.emailInvalid' })),
      phone_number: z.string().trim().min(1, { error: 'prospects.validation.phoneRequired' }),
      source: z.enum(PROSPECT_SOURCES),
      engagement_type: z.enum(ENGAGEMENT_TYPES),
      desired_move_date: z.string(),
      budget_min: z.string(),
      budget_max: z.string(),
      notes: z.string().trim().max(2000, { error: 'prospects.validation.tooLong' }),
    })
    .superRefine((v, ctx) => {
      const issue = (path: string, message: string) =>
        ctx.addIssue({ code: 'custom', path: [path], message })
      const phone = phoneError(v.phone_number)
      if (phone) issue('phone_number', phone)
      const move = v.desired_move_date
      if (opts.savedMoveDate && !move)
        issue('desired_move_date', 'prospects.validation.moveDateKept')
      if (move && move < opts.today && move !== opts.savedMoveDate)
        issue('desired_move_date', 'prospects.validation.moveDatePast')
      if (!isBudget(v.budget_min, currency))
        issue('budget_min', 'prospects.validation.amountInvalid')
      if (!isBudget(v.budget_max, currency))
        issue('budget_max', 'prospects.validation.amountInvalid')
      if (
        v.budget_min?.trim() &&
        v.budget_max?.trim() &&
        isBudget(v.budget_min, currency) &&
        isBudget(v.budget_max, currency) &&
        parseAmount(v.budget_max) < parseAmount(v.budget_min)
      )
        issue('budget_max', 'prospects.validation.maxBelowMin')
    }, always)
}

export type ProspectFormValues = z.infer<ReturnType<typeof prospectFormSchema>>

export function emptyProspectForm(): ProspectFormValues {
  return {
    salutation: 'none',
    first_name: '',
    last_name: '',
    email: '',
    phone_number: '',
    source: 'walk_in',
    engagement_type: 'rental',
    desired_move_date: '',
    budget_min: '',
    budget_max: '',
    notes: '',
  }
}

/** A saved prospect as form values (amounts back in major units). */
export function prospectToFormValues(p: ApiProspect): ProspectFormValues {
  const major = (money?: { amount: number; currency: string } | null) =>
    money?.amount ? String(money.amount / 10 ** currencyDigits(money.currency)) : ''
  return {
    salutation: (SALUTATIONS as readonly string[]).includes(p.salutation ?? '')
      ? (p.salutation as ProspectFormValues['salutation'])
      : 'none',
    first_name: p.first_name,
    last_name: p.last_name,
    email: p.email,
    phone_number: p.phone_number,
    source: (PROSPECT_SOURCES as readonly string[]).includes(p.source)
      ? (p.source as ProspectFormValues['source'])
      : 'walk_in',
    engagement_type: (ENGAGEMENT_TYPES as readonly string[]).includes(p.engagement_type ?? '')
      ? (p.engagement_type as ProspectFormValues['engagement_type'])
      : 'rental',
    desired_move_date: toDay(p.desired_move_date),
    budget_min: major(p.budget_range?.min),
    budget_max: major(p.budget_range?.max),
    notes: p.notes ?? '',
  }
}

/** The budget as the API takes it; just `{ currency }` when there is none. */
function budgetRange(v: ProspectFormValues, currency: string) {
  const min = v.budget_min.trim() ? toMinor(v.budget_min, currency) : undefined
  const max = v.budget_max.trim() ? toMinor(v.budget_max, currency) : undefined
  return {
    ...(min !== undefined ? { min: { amount: min, currency } } : {}),
    ...(max !== undefined ? { max: { amount: max, currency } } : {}),
    currency,
  }
}

/** POST /prospects body. */
export function toCreateProspectPayload(
  v: ProspectFormValues,
  currency: string,
): CreateProspectPayload {
  const budget = budgetRange(v, currency)
  return {
    email: v.email.trim(),
    first_name: v.first_name.trim(),
    last_name: v.last_name.trim(),
    phone_number: v.phone_number.trim(),
    ...(v.salutation !== 'none' ? { salutation: v.salutation } : {}),
    engagement_type: v.engagement_type,
    ...(v.desired_move_date ? { desired_move_date: toTimestamp(v.desired_move_date) } : {}),
    ...(budget.min || budget.max ? { budget_range: budget } : {}),
    source: v.source,
    ...(v.notes.trim() ? { notes: v.notes.trim() } : {}),
  }
}

/**
 * PUT /prospects/:id body. The form doesn't choose properties (they are chosen
 * when a visit is scheduled, as in the old app): the prospect's own are sent
 * back unchanged. The budget is always sent: a range with no amounts removes it.
 */
export function toUpdateProspectPayload(
  v: ProspectFormValues,
  currency: string,
  original: ApiProspect,
): UpdateProspectPayload {
  return {
    first_name: v.first_name.trim(),
    last_name: v.last_name.trim(),
    phone_number: v.phone_number.trim(),
    salutation: v.salutation === 'none' ? '' : v.salutation,
    engagement_type: v.engagement_type,
    interested_properties: original.interested_properties ?? [],
    ...(v.desired_move_date ? { desired_move_date: toTimestamp(v.desired_move_date) } : {}),
    budget_range: budgetRange(v, currency),
    notes: v.notes.trim(),
  }
}

/** The reject dialog: the backend requires a reason (domain Reject). */
export const rejectProspectSchema = z.object({
  reason: z
    .string()
    .trim()
    .min(1, { error: 'prospects.validation.reasonRequired' })
    .max(500, { error: 'prospects.validation.tooLong' }),
})

/** A stage move's note: optional, kept in the prospect's history. */
export const stepNoteSchema = z.object({
  note: z.string().trim().max(500, { error: 'prospects.validation.tooLong' }),
})

/** Start vetting: how deep the checks go, and approve on a pass or not. */
export const startVettingSchema = z.object({
  workflow_type: z.enum(VETTING_TYPES),
  auto_approve: z.boolean(),
})

/** Convert to renter: the property they move into and the day they do. */
export const convertToRenterSchema = z.object({
  property_id: z.string().min(1, { error: 'prospects.validation.propertyRequired' }),
  move_in_date: z.string().min(1, { error: 'prospects.validation.moveInRequired' }),
  notes: z.string().trim().max(500, { error: 'prospects.validation.tooLong' }),
})

const TIME = /^([01]\d|2[0-3]):[0-5]\d$/

/** Schedule a visit: 1 to 3 properties, a day from today, a start before the end. */
/** The calendar event types the old app's event form offers (CreateEventModal). */
export const VISIT_EVENT_TYPES = [
  'viewing',
  'interview',
  'inspection',
  'deadline',
  'meeting',
  'follow_up',
  'contract_signing',
  'delivery',
] as const

/**
 * Schedule a visit, as the old app's two steps (properties, then the calendar
 * event): up to three properties, the event's title and type, the day (not in
 * the past), all day or from–to (end after start), where, and a description.
 */
export function visitSchema(today: string) {
  return z
    .object({
      property_ids: z
        .array(z.string())
        .min(1, { error: 'prospects.validation.visitPropertyRequired' })
        .max(3, { error: 'prospects.validation.visitPropertyMax' }),
      title: z
        .string()
        .trim()
        .min(1, { error: 'prospects.validation.visitTitleRequired' })
        .max(200, { error: 'prospects.validation.tooLong' }),
      event_type: z.enum(VISIT_EVENT_TYPES),
      date: z.string().min(1, { error: 'prospects.validation.visitDateRequired' }),
      all_day: z.boolean(),
      start: z.string(),
      end: z.string(),
      location: z.string().trim().max(200, { error: 'prospects.validation.tooLong' }),
      description: z.string().trim().max(1000, { error: 'prospects.validation.tooLong' }),
    })
    .superRefine((v, ctx) => {
      const issue = (path: string, message: string) =>
        ctx.addIssue({ code: 'custom', path: [path], message })
      if (v.date && v.date < today) issue('date', 'prospects.validation.visitDatePast')
      if (v.all_day) return
      if (!TIME.test(v.start ?? '')) issue('start', 'prospects.validation.timeInvalid')
      if (!TIME.test(v.end ?? '')) issue('end', 'prospects.validation.timeInvalid')
      else if (TIME.test(v.start ?? '') && v.end <= v.start)
        issue('end', 'prospects.validation.endBeforeStart')
    }, always)
}
export type VisitValues = z.infer<ReturnType<typeof visitSchema>>

/** The latest birthday that makes an adult (18) on `today`. */
export function adultBefore(today: string): string {
  const [y, m, d] = today.split('-').map(Number)
  return `${String(y! - 18).padStart(4, '0')}-${String(m).padStart(2, '0')}-${String(d).padStart(2, '0')}`
}

const required = (key: string) => z.string().trim().min(1, { error: key })
const phoneRequired = z
  .string()
  .trim()
  .min(1, { error: 'prospects.validation.phoneRequired' })
  .superRefine((v, ctx) => {
    const problem = phoneError(v)
    if (problem) ctx.addIssue({ code: 'custom', message: problem })
  })
const wholeNumber = (max: number) =>
  z
    .string()
    .trim()
    .refine((v) => v === '' || (/^\d+$/.test(v) && Number(v) <= max), {
      error: 'prospects.validation.wholeNumber',
    })

/**
 * The application (SubmitApplicationRequest). The backend requires a date of
 * birth, an employment status and at least one reference; like the old app,
 * the applicant must be an adult, give a previous address, an emergency
 * contact, their employer's contact, and consent to the credit check.
 */
export function applicationSchema(currency: string, today: string) {
  return z
    .object({
      date_of_birth: required('prospects.validation.dateOfBirthRequired'),
      number_of_children: wholeNumber(20),
      street: required('prospects.validation.streetRequired'),
      city: required('prospects.validation.cityRequired'),
      country: required('prospects.validation.countryRequired'),
      emergency_name: required('prospects.validation.contactNameRequired'),
      emergency_phone: phoneRequired,
      employment_status: z.enum(EMPLOYMENT_STATUSES),
      employer_name: z.string().trim().max(100, { error: 'prospects.validation.tooLong' }),
      job_title: z.string().trim().max(100, { error: 'prospects.validation.tooLong' }),
      employer_contact_name: required('prospects.validation.contactNameRequired'),
      employer_contact_phone: phoneRequired,
      monthly_income: z.string(),
      years_employed: wholeNumber(60),
      income_verified: z.boolean(),
      references: z
        .array(
          z.object({
            name: required('prospects.validation.referenceNameRequired'),
            relationship: z.enum(REFERENCE_RELATIONSHIPS),
            phone: phoneRequired,
            years_known: wholeNumber(80),
          }),
        )
        .min(1, { error: 'prospects.validation.referenceRequired' })
        .max(5),
      consent_credit_check: z
        .boolean()
        .refine((v) => v, { error: 'prospects.validation.consentRequired' }),
    })
    .superRefine((v, ctx) => {
      const issue = (path: string, message: string) =>
        ctx.addIssue({ code: 'custom', path: [path], message })
      if (v.date_of_birth && v.date_of_birth > adultBefore(today))
        issue('date_of_birth', 'prospects.validation.adultOnly')
      if (!isBudget(v.monthly_income, currency))
        issue('monthly_income', 'prospects.validation.amountInvalid')
    }, always)
}
export type ApplicationValues = z.infer<ReturnType<typeof applicationSchema>>

export function emptyApplication(): ApplicationValues {
  return {
    date_of_birth: '',
    number_of_children: '0',
    street: '',
    city: '',
    country: '',
    emergency_name: '',
    emergency_phone: '',
    employment_status: 'employed',
    employer_name: '',
    job_title: '',
    employer_contact_name: '',
    employer_contact_phone: '',
    monthly_income: '',
    years_employed: '',
    income_verified: false,
    references: [{ name: '', relationship: 'former_landlord', phone: '', years_known: '' }],
    consent_credit_check: false,
  }
}

const int = (v: string) => (v ? Number(v) : 0)

export function toApplicationPayload(
  v: ApplicationValues,
  currency: string,
): SubmitApplicationPayload {
  const income = v.monthly_income.trim() ? toMinor(v.monthly_income, currency) : 0
  return {
    personal_info: {
      date_of_birth: toTimestamp(v.date_of_birth),
      number_of_children: int(v.number_of_children),
      previous_address: { street: v.street, city: v.city, country: v.country },
      emergency_contact: {
        name: v.emergency_name,
        phone_number: v.emergency_phone,
      },
    },
    employment_info: {
      employment_status: v.employment_status,
      ...(v.employer_name ? { employer_name: v.employer_name } : {}),
      ...(v.job_title ? { job_title: v.job_title } : {}),
      employer_contact: { name: v.employer_contact_name, phone_number: v.employer_contact_phone },
      ...(income ? { monthly_income: { amount: income, currency } } : {}),
      income_verified: v.income_verified,
      years_employed: int(v.years_employed),
    },
    references: v.references.map((r) => ({
      name: r.name,
      relationship: r.relationship,
      phone: r.phone,
      years_known: int(r.years_known),
    })),
    consent_credit_check: v.consent_credit_check,
  }
}

/** What a proforma step asks for: a justification, a new validity date and reason, or a note. */
export const PROFORMA_STEPS = [
  'accept',
  'extend',
  'revise',
  'withdraw',
  'approve',
  'reject',
  'create_lease',
] as const
export type ProformaStep = (typeof PROFORMA_STEPS)[number]

/**
 * The step dialog's form. Accepting terms that differ from the agency's needs
 * a justification (APPROVAL_JUSTIFICATION_REQUIRED); extending needs a date
 * after the current validity; rejecting needs a note (APPROVAL_NOTE_REQUIRED).
 */
export function proformaStepSchema(
  step: ProformaStep,
  opts: { justificationRequired: boolean; validUntil?: string | null },
) {
  return z
    .object({
      text: z.string().trim().max(1000, { error: 'prospects.validation.tooLong' }),
      valid_until: z.string(),
    })
    .superRefine((v, ctx) => {
      const issue = (path: string, message: string) =>
        ctx.addIssue({ code: 'custom', path: [path], message })
      if (step === 'accept' && opts.justificationRequired && !v.text)
        issue('text', 'prospects.validation.justificationRequired')
      if (step === 'reject' && !v.text) issue('text', 'prospects.validation.rejectNoteRequired')
      if (step === 'extend') {
        if (!v.valid_until) issue('valid_until', 'prospects.validation.validUntilRequired')
        else if (opts.validUntil && v.valid_until <= opts.validUntil.slice(0, 10))
          issue('valid_until', 'prospects.validation.validUntilLater')
      }
    }, always)
}
export type ProformaStepValues = z.infer<ReturnType<typeof proformaStepSchema>>
