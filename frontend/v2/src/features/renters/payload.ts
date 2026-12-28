import { toMinorUnits } from '@/features/properties/create/units'
import { apiRenterType, isPersonType } from './types'
import type {
  RenterBasicsValues,
  RenterEmploymentValues,
  RenterFinancialValues,
  RenterIdentityValues,
} from './schemas'

/** Form values → request bodies, in the shapes of the API docs (`date` / `date-time`). */
const instant = (day: string) => (day ? `${day}T00:00:00Z` : undefined)

type Names = Pick<
  RenterBasicsValues,
  'first_name' | 'last_name' | 'company_name' | 'registration_number' | 'contact_person_name'
> & { renter_type: string }
const names = (v: Names) =>
  isPersonType(v.renter_type)
    ? { first_name: v.first_name, last_name: v.last_name }
    : {
        company_name: v.company_name,
        registration_number: v.registration_number,
        contact_person_name: v.contact_person_name,
      }

export function toCreateRenterPayload(v: RenterBasicsValues) {
  return {
    renter_type: apiRenterType(v.renter_type),
    ...names(v),
    salutation: v.salutation || undefined,
    email: v.email,
    phone: v.phone,
    secondary_phone: v.secondary_phone || undefined,
    date_of_birth: instant(v.date_of_birth),
  }
}

/**
 * The type cannot change after creation. "" clears the title and the second
 * phone; a birth date cannot be cleared, so an empty one is not sent.
 */
export function toUpdateRenterPayload(
  v: Omit<RenterBasicsValues, 'renter_type'> & { renter_type: string },
) {
  return {
    ...names(v),
    salutation: v.salutation,
    email: v.email || undefined,
    phone: v.phone,
    secondary_phone: v.secondary_phone,
    date_of_birth: instant(v.date_of_birth),
  }
}

export function toEmploymentPayload(v: RenterEmploymentValues) {
  return {
    ...v,
    start_date: v.start_date,
    years_employed: v.years_employed ? Number(v.years_employed) : 0,
  }
}

export function toFinancialPayload(v: RenterFinancialValues, currency: string) {
  const amount = toMinorUnits(v.monthly_income, currency)
  const bank = v.bank_name || v.account_type || v.account_exists
  return {
    monthly_income: amount ? { amount, currency } : undefined,
    credit_score: v.credit_score ? Number(v.credit_score) : undefined,
    bank_info: bank
      ? {
          bank_name: v.bank_name,
          account_type: v.account_type,
          account_exists: v.account_exists,
        }
      : undefined,
  }
}

/** A passport number also goes in passport_number. Empty fields keep what is saved. */
export function toIdentityPayload(v: RenterIdentityValues) {
  return {
    government_id_type: v.government_id_type,
    ...(v.government_id ? { government_id: v.government_id } : {}),
    ...(v.government_id && v.government_id_type === 'passport'
      ? { passport_number: v.government_id }
      : {}),
    ...(v.nationality ? { nationality: v.nationality } : {}),
    ...(v.place_of_birth ? { place_of_birth: v.place_of_birth } : {}),
  }
}
