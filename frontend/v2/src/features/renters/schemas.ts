import { z } from 'zod'

import { isEmail } from '@/features/auth/schemas'
import { phoneError } from '@/lib/phone'
import { matchesPattern } from './countryForms'
import { EMPLOYMENT_TYPES, ID_TYPES, isPersonType, RENTER_TYPES, SALUTATIONS } from './types'

// Messages are i18n keys; FormMessage translates them.

const text = (max: number) => z.string().trim().max(max, { error: 'renters.validation.tooLong' })
const required = (max: number) => text(max).min(1, { error: 'renters.validation.required' })

/** A real YYYY-MM-DD day. */
export const isDay = (value: string) => {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(value)) return false
  const date = new Date(`${value}T00:00:00Z`)
  return !Number.isNaN(date.getTime()) && date.toISOString().slice(0, 10) === value
}
const today = () => new Date().toISOString().slice(0, 10)
const optionalDay = z
  .string()
  .trim()
  .refine((v) => v === '' || isDay(v), { error: 'renters.validation.date' })
const pastDay = optionalDay.refine((v) => v === '' || (v <= today() && v >= '1900-01-01'), {
  error: 'renters.validation.pastDate',
})

const phone = (isRequired: boolean) =>
  z
    .string()
    .trim()
    .superRefine((value, ctx) => {
      if (!value) {
        if (isRequired) ctx.addIssue({ code: 'custom', message: 'renters.validation.required' })
        return
      }
      const problem = phoneError(value)
      if (problem) ctx.addIssue({ code: 'custom', message: problem })
    })

const email = (isRequired: boolean) =>
  z
    .string()
    .trim()
    .max(254, { error: 'renters.validation.tooLong' })
    .superRefine((value, ctx) => {
      if (!value) {
        if (isRequired) ctx.addIssue({ code: 'custom', message: 'renters.validation.required' })
      } else if (!isEmail(value)) {
        ctx.addIssue({ code: 'custom', message: 'renters.validation.email' })
      }
    })

/** Name, contact and birth date: POST /renters and PUT /renters/:id. */
export const renterBasicsSchema = z
  .object({
    renter_type: z.enum(RENTER_TYPES),
    salutation: z.enum(['', ...SALUTATIONS]),
    first_name: text(100),
    last_name: text(100),
    company_name: text(200),
    registration_number: text(100),
    contact_person_name: text(200),
    email: email(true),
    phone: phone(true),
    secondary_phone: phone(false),
    date_of_birth: pastDay,
  })
  .superRefine((v, ctx) => {
    const names = isPersonType(v.renter_type)
      ? (['first_name', 'last_name'] as const)
      : (['company_name'] as const)
    for (const name of names) {
      if (!v[name])
        ctx.addIssue({ code: 'custom', path: [name], message: 'renters.validation.required' })
    }
  })

export const renterEmploymentSchema = z.object({
  employer_name: required(200),
  job_title: required(150),
  employment_type: z.enum(EMPLOYMENT_TYPES, { error: 'renters.validation.required' }),
  start_date: required(10).refine((v) => isDay(v) && v <= today(), {
    error: 'renters.validation.pastDate',
  }),
  employer_contact: text(100),
  employer_address: text(300),
  years_employed: z
    .string()
    .trim()
    .refine((v) => v === '' || (/^\d{1,2}$/.test(v) && Number(v) <= 80), {
      error: 'renters.validation.years',
    }),
  is_current_job: z.boolean(),
})

/**
 * PUT /renters/:id/financial replaces all of it: the form starts from the
 * renter's saved values, and an emptied field clears the saved one.
 */
export const renterFinancialSchema = z.object({
  monthly_income: z
    .string()
    .trim()
    .refine(
      (v) => {
        if (v === '') return true
        const plain = v.replace(/\s/g, '').replace(',', '.')
        return /^\d{1,12}(\.\d{1,2})?$/.test(plain) && Number(plain) > 0
      },
      { error: 'renters.validation.amount' },
    ),
  credit_score: z
    .string()
    .trim()
    .refine((v) => v === '' || (/^\d{3}$/.test(v) && Number(v) >= 300 && Number(v) <= 850), {
      error: 'renters.validation.creditScore',
    }),
  bank_name: text(150),
  account_type: z.enum(['', 'checking', 'savings']),
  account_exists: z.boolean(),
})

/** PUT /renters/:id/identity, the fields the API docs list. */
export const renterIdentitySchema = z.object({
  government_id_type: z.enum(ID_TYPES, { error: 'renters.validation.required' }),
  /** Empty keeps the saved number: it is only ever shown masked. */
  government_id: text(50).refine((v) => v === '' || /^[A-Za-z0-9 ./-]+$/.test(v), {
    error: 'renters.validation.idNumber',
  }),
  nationality: text(100),
  place_of_birth: text(200),
})

/** The address inputs of the edit form, one per field of `postal_address`. */
export const ADDRESS_KEYS = [
  'address_line1',
  'address_line2',
  'address_locality',
  'address_region',
  'address_postal_code',
] as const

/**
 * The edit form. One Save button, several endpoints (see edit.ts), so a section
 * is only required once something in it has changed.
 */
export function renterEditSchema(saved: {
  hadEmail: boolean
  taxPattern?: string
  values: Record<string, string>
}) {
  return z
    .object({
      renter_type: z.string().min(1),
      legal_form: text(60),
      tax_number: text(60).refine(
        // A saved number that no longer fits the rule must not block other changes.
        (v) => v === saved.values.tax_number || matchesPattern(v, saved.taxPattern),
        { error: 'renters.validation.taxNumber' },
      ),
      address_line1: text(200),
      address_line2: text(200),
      address_locality: text(100),
      address_region: text(100),
      address_postal_code: text(20),
      address_country: text(2),
      address_kind: text(30),
      salutation: z.enum(['', ...SALUTATIONS]),
      first_name: text(100),
      last_name: text(100),
      company_name: text(200),
      registration_number: text(100),
      contact_person_name: text(200),
      email: email(saved.hadEmail),
      phone: phone(true),
      secondary_phone: phone(false),
      date_of_birth: pastDay,
      emergency_name: text(200),
      emergency_phone: phone(false),
      emergency_relationship: text(50),
      id_type: z.enum(['', ...ID_TYPES]),
      id_number: renterIdentitySchema.shape.government_id,
      employer_name: text(200),
      job_title: text(150),
      employment_type: z.enum(['', ...EMPLOYMENT_TYPES]),
      start_date: optionalDay.refine((v) => v === '' || v <= today(), {
        error: 'renters.validation.pastDate',
      }),
      monthly_income: renterFinancialSchema.shape.monthly_income,
    })
    .superRefine((v, ctx) => {
      const need = (path: keyof typeof v) => {
        if (!v[path])
          ctx.addIssue({ code: 'custom', path: [path], message: 'renters.validation.required' })
      }
      const changed = (key: keyof typeof v) => v[key] !== saved.values[key]
      if (isPersonType(v.renter_type)) {
        need('first_name')
        need('last_name')
      } else {
        need('company_name')
      }
      if (v.id_number) need('id_type')
      // Employer and job title may be saved alone; the full record needs all four.
      const job = ['employer_name', 'job_title', 'employment_type', 'start_date'] as const
      if (job.some(changed) && (v.employment_type || v.start_date)) job.forEach(need)
      if (ADDRESS_KEYS.some(changed) && ADDRESS_KEYS.some((key) => v[key])) {
        need('address_line1')
        need('address_locality')
      }
    })
}

export type RenterEditValues = z.output<ReturnType<typeof renterEditSchema>>
export type RenterBasicsValues = z.output<typeof renterBasicsSchema>
export type RenterEmploymentValues = z.output<typeof renterEmploymentSchema>
export type RenterFinancialValues = z.output<typeof renterFinancialSchema>
export type RenterIdentityValues = z.output<typeof renterIdentitySchema>
