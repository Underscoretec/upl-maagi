import { z } from 'zod'

import { isEmail } from '@/features/auth/schemas'
import { matchesPattern } from '@/features/renters/countryForms'
import { SALUTATIONS } from '@/features/renters/types'
import { phoneError } from '@/lib/phone'
import { isPersonOwner } from '../types'

// Messages are i18n keys; FormMessage translates them.

const text = (max: number) => z.string().trim().max(max, { error: 'owners.validation.tooLong' })
const salutation = z.enum(['', ...SALUTATIONS])
const optionalPhone = text(30).superRefine((value, ctx) => {
  const problem = value ? phoneError(value) : null
  if (problem) ctx.addIssue({ code: 'custom', message: problem })
})
const always = { when: () => true }

/** What the agency's country asks, from its UI schemas. */
export interface OwnerWizardRules {
  /** The tax number's pattern (party_tax_identity), when the country has one. */
  taxPattern?: string
  /** The postal address parts the country requires (postal_address), e.g. line1 and locality. */
  postalRequired?: string[]
}

/** The postal address parts the form asks for, by the country pack's key. */
const ADDRESS_PARTS = {
  line1: 'address_line1',
  line2: 'address_line2',
  locality: 'address_locality',
  region: 'address_region',
  postal_code: 'address_postal_code',
} as const
type AddressValues = Record<(typeof ADDRESS_PARTS)[keyof typeof ADDRESS_PARTS], string> & {
  postal_later: boolean
}
/** Whether the form is giving a postal address now (any part typed, not "later"). */
const givesAddress = (v: AddressValues) =>
  !v.postal_later && Object.values(ADDRESS_PARTS).some((field) => !!v[field].trim())

/**
 * The owner wizard (maagi-ui's OwnerCreateView). Its rules:
 * - a person (individual, sole proprietor): first and last name;
 * - an organisation or an estate: its name and its representative;
 * - an email, valid phone numbers, a tax number in the country's format;
 * - the estate's heirs a whole number, its date of death not in the future;
 * - a postal address is optional, but once one is given, every part the
 *   country requires (the server refuses it otherwise);
 * The legal form is optional, as in maagi-ui.
 */
export function ownerWizardSchema(rules: () => OwnerWizardRules = () => ({})) {
  return z
    .object({
      owner_type: z.string().min(1, { error: 'owners.validation.typeRequired' }),
      salutation,
      first_name: text(100),
      last_name: text(100),
      /** The registered name, or the estate's label. */
      company_name: text(200),
      display_name: text(200),
      legal_form: text(50),
      manager_salutation: salutation,
      manager_name: text(200),
      manager_capacity: text(50),
      deceased_salutation: salutation,
      deceased_name: text(200),
      death_date: z.string(),
      heir_count: z.string().trim(),
      email: z
        .string()
        .trim()
        .min(1, { error: 'owners.validation.emailRequired' })
        .max(254, { error: 'owners.validation.tooLong' })
        .refine((v) => !v || v.length > 254 || isEmail(v), {
          error: 'owners.validation.emailInvalid',
        }),
      phone: optionalPhone,
      secondary_phone: optionalPhone,
      address_kind: z.string(),
      address_line1: text(200),
      address_line2: text(200),
      address_locality: text(100),
      address_region: text(100),
      address_postal_code: text(20),
      /** "Provide the address later". */
      postal_later: z.boolean(),
      national_id: text(50),
      passport_number: text(50),
      tax_id: text(50),
      /** The invitation goes to `email` (the review step lets it be corrected there). */
      send_invitation: z.boolean(),
      /** Edit only: a new owner is always created active. */
      status: z.string(),
    })
    .refine((v) => !isPersonOwner(v.owner_type) || !!v.first_name, {
      path: ['first_name'],
      error: 'owners.validation.firstNameRequired',
      ...always,
    })
    .refine((v) => !isPersonOwner(v.owner_type) || !!v.last_name, {
      path: ['last_name'],
      error: 'owners.validation.lastNameRequired',
      ...always,
    })
    .refine((v) => isPersonOwner(v.owner_type) || !!v.company_name, {
      path: ['company_name'],
      error: 'owners.validation.entityNameRequired',
      ...always,
    })
    .refine((v) => isPersonOwner(v.owner_type) || !!v.manager_name, {
      path: ['manager_name'],
      error: 'owners.validation.representativeRequired',
      ...always,
    })
    .refine((v) => !v.heir_count || /^[1-9][0-9]{0,2}$/.test(v.heir_count), {
      path: ['heir_count'],
      error: 'owners.wizard.errors.heirCount',
      ...always,
    })
    .refine((v) => !v.death_date || v.death_date <= new Date().toISOString().slice(0, 10), {
      path: ['death_date'],
      error: 'owners.wizard.errors.deathDateFuture',
      ...always,
    })
    .refine((v) => matchesPattern(v.tax_id, rules().taxPattern), {
      path: ['tax_id'],
      error: 'owners.validation.taxIdInvalid',
      ...always,
    })
    .superRefine((v, ctx) => {
      if (!givesAddress(v)) return
      for (const [key, field] of Object.entries(ADDRESS_PARTS)) {
        if ((rules().postalRequired ?? []).includes(key) && !v[field].trim()) {
          ctx.addIssue({ code: 'custom', path: [field], message: 'owners.validation.addressPartRequired' })
        }
      }
    }, always)
}

export type OwnerWizardInput = z.input<ReturnType<typeof ownerWizardSchema>>
export type OwnerWizardValues = z.output<ReturnType<typeof ownerWizardSchema>>

export const EMPTY_WIZARD: OwnerWizardInput = {
  owner_type: 'individual',
  salutation: '',
  first_name: '',
  last_name: '',
  company_name: '',
  display_name: '',
  legal_form: '',
  manager_salutation: '',
  manager_name: '',
  manager_capacity: '',
  deceased_salutation: '',
  deceased_name: '',
  death_date: '',
  heir_count: '',
  email: '',
  phone: '',
  secondary_phone: '',
  address_kind: 'po_box',
  address_line1: '',
  address_line2: '',
  address_locality: '',
  address_region: '',
  address_postal_code: '',
  postal_later: false,
  national_id: '',
  passport_number: '',
  tax_id: '',
  send_invitation: false,
  status: 'active',
}
