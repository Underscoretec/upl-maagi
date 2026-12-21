import { z } from 'zod'

import { isEmail, isPhoneNumber } from '@/features/auth/schemas'
import { OWNER_STATUSES, OWNER_TYPES } from './types'

// Messages are i18n keys; FormMessage translates them.

const text = (max: number) => z.string().trim().max(max, { error: 'owners.validation.tooLong' })

const optionalPhone = text(30).refine((value) => !value || isPhoneNumber(value), {
  error: 'owners.validation.phoneInvalid',
})

/** Always check the type-dependent rules, even when another field is invalid, so every error shows at once. */
const always = { when: () => true }

/**
 * The owner form (new and edit). Mirrors the backend's Owner.Validate (owner/domain/owner.go):
 * - individual: first and last name;
 * - company, trust, partnership, joint tenancy: the entity's name;
 * - joint tenancy: also its representative (manager_name).
 * Plus what the backend should check but does not (see CreateOwnerPayload):
 * a valid email, and phone numbers that look like phone numbers.
 */
export const ownerFormSchema = z
  .object({
    owner_type: z.enum(OWNER_TYPES, { error: 'owners.validation.typeRequired' }),
    /** Only the edit form shows it; new owners always start active. */
    status: z.enum(OWNER_STATUSES),
    first_name: text(100),
    last_name: text(100),
    company_name: text(200),
    manager_name: text(200),
    // No `abort: true` here: an explicitly aborted issue would also skip the
    // name rules below, so the format check skips empty and over-long values itself.
    email: z
      .string()
      .trim()
      .min(1, { error: 'owners.validation.emailRequired' })
      .max(254, { error: 'owners.validation.tooLong' })
      .refine((value) => !value || value.length > 254 || isEmail(value), {
        error: 'owners.validation.emailInvalid',
      }),
    phone: optionalPhone,
    secondary_phone: optionalPhone,
    street: text(200),
    city: text(100),
    postal_code: text(20),
    country: text(100),
    national_id: text(50),
    passport_number: text(50),
    tax_id: text(50),
    send_invitation: z.boolean(),
  })
  .refine((v) => v.owner_type !== 'individual' || !!v.first_name, {
    path: ['first_name'],
    error: 'owners.validation.firstNameRequired',
    ...always,
  })
  .refine((v) => v.owner_type !== 'individual' || !!v.last_name, {
    path: ['last_name'],
    error: 'owners.validation.lastNameRequired',
    ...always,
  })
  .refine((v) => v.owner_type === 'individual' || !!v.company_name, {
    path: ['company_name'],
    error: 'owners.validation.entityNameRequired',
    ...always,
  })
  .refine((v) => v.owner_type !== 'joint_tenancy' || !!v.manager_name, {
    path: ['manager_name'],
    error: 'owners.validation.representativeRequired',
    ...always,
  })

export type OwnerFormInput = z.input<typeof ownerFormSchema>
export type OwnerFormValues = z.output<typeof ownerFormSchema>

/** An empty form: an individual, no invitation. */
export const EMPTY_OWNER: OwnerFormInput = {
  owner_type: 'individual',
  status: 'active',
  first_name: '',
  last_name: '',
  company_name: '',
  manager_name: '',
  email: '',
  phone: '',
  secondary_phone: '',
  street: '',
  city: '',
  postal_code: '',
  country: '',
  national_id: '',
  passport_number: '',
  tax_id: '',
  send_invitation: false,
}

/* ------------------------------------------------------------------ */
/* Bank account form (owner details page)                              */
/* ------------------------------------------------------------------ */

/** The account types the backend accepts (bank_account_service.go). */
export const BANK_ACCOUNT_TYPES = ['bank', 'mobile_money', 'cash', 'other'] as const

/**
 * POST /owners/{id}/bank-accounts: holder, bank and account number are the
 * backend's required fields. The rest is optional; an empty currency lets the
 * backend choose its default.
 */
export const bankAccountFormSchema = z.object({
  account_holder_name: z
    .string()
    .trim()
    .min(1, { error: 'owners.bank.validation.holderRequired' })
    .max(200, { error: 'owners.validation.tooLong' }),
  bank_name: z
    .string()
    .trim()
    .min(1, { error: 'owners.bank.validation.bankRequired' })
    .max(200, { error: 'owners.validation.tooLong' }),
  account_number: z
    .string()
    .trim()
    .min(1, { error: 'owners.bank.validation.numberRequired' })
    .max(64, { error: 'owners.validation.tooLong' }),
  account_type: z.enum(BANK_ACCOUNT_TYPES),
  iban: z.string().trim().max(64, { error: 'owners.validation.tooLong' }),
  currency: z
    .string()
    .trim()
    .refine((v) => v === '' || /^[A-Za-z]{3}$/.test(v), {
      error: 'owners.bank.validation.currencyInvalid',
    }),
  is_primary: z.boolean(),
})
export type BankAccountFormInput = z.input<typeof bankAccountFormSchema>
export type BankAccountFormValues = z.output<typeof bankAccountFormSchema>

export const EMPTY_BANK_ACCOUNT: BankAccountFormInput = {
  account_holder_name: '',
  bank_name: '',
  account_number: '',
  account_type: 'bank',
  iban: '',
  currency: '',
  is_primary: false,
}
