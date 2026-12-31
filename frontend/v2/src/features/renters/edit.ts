import { EMPLOYMENT_TYPES, ID_TYPES, isPersonType, partyType, SALUTATIONS } from './types'
import type { ApiRenter, ApiRenterIdentity } from './types'
import {
  getRenterDetail,
  setRenterEmployment,
  setRenterFinancial,
  updateRenter,
  updateRenterIdentity,
} from './api'
import {
  toEmploymentPayload,
  toFinancialPayload,
  toIdentityPayload,
  toUpdateRenterPayload,
} from './payload'
import { ADDRESS_KEYS, type RenterEditValues } from './schemas'
import { fromMinorUnits } from '@/features/properties/create/units'

const known = <T extends string>(values: readonly T[], value?: string | null) =>
  (values as readonly string[]).includes(value ?? '') ? (value as T) : ''
const day = (value?: string | null) => value?.slice(0, 10) ?? ''

export function editValues(
  renter: ApiRenter,
  identity?: ApiRenterIdentity | null,
): RenterEditValues {
  const job = renter.employment_info
  return {
    renter_type: partyType(renter.renter_type),
    legal_form: renter.legal_form ?? '',
    tax_number: renter.tax_number ?? '',
    ...postalFormValues(renter),
    salutation: known(SALUTATIONS, renter.salutation),
    first_name: renter.first_name ?? '',
    last_name: renter.last_name ?? '',
    company_name: renter.company_name ?? '',
    registration_number: renter.registration_number ?? '',
    contact_person_name: renter.contact_person_name ?? '',
    email: renter.email ?? '',
    phone: renter.phone ?? '',
    secondary_phone: renter.secondary_phone ?? '',
    date_of_birth: day(renter.date_of_birth),
    emergency_name: renter.emergency_contact?.name ?? '',
    emergency_phone: renter.emergency_contact?.phone ?? '',
    emergency_relationship: renter.emergency_contact?.relationship ?? '',
    id_type: known(ID_TYPES, identity?.government_id_type ?? renter.id_type),
    // Only ever shown masked: empty keeps the saved number.
    id_number: '',
    employer_name: job?.employer_name ?? '',
    job_title: job?.job_title ?? '',
    employment_type: known(EMPLOYMENT_TYPES, job?.employment_type),
    start_date: day(job?.start_date),
    monthly_income: renter.monthly_income?.amount
      ? fromMinorUnits(renter.monthly_income.amount, renter.monthly_income.currency)
      : '',
  }
}

type Key = keyof RenterEditValues
export const EDIT_STEPS = {
  details: [
    'renter_type',
    'legal_form',
    'tax_number',
    'address_line1',
    'address_line2',
    'address_locality',
    'address_region',
    'address_postal_code',
    'address_country',
    'address_kind',
    'salutation',
    'first_name',
    'last_name',
    'company_name',
    'registration_number',
    'contact_person_name',
    'email',
    'phone',
    'secondary_phone',
    'date_of_birth',
    'emergency_name',
    'emergency_phone',
    'emergency_relationship',
  ],
  identity: ['id_type', 'id_number'],
  employment: ['employer_name', 'job_title', 'employment_type', 'start_date'],
  income: ['monthly_income'],
} as const satisfies Record<string, readonly Key[]>
export type EditStep = keyof typeof EDIT_STEPS

export const changedKeys = (values: RenterEditValues, saved: RenterEditValues) =>
  (Object.keys(saved) as Key[]).filter((key) => (values[key] ?? '') !== saved[key])

const normalized = (value?: string | null) => (value ?? '').trim().toUpperCase()

/** Fields the API docs do not list for PUT /renters/:id: did the server keep them? */
const UNDOCUMENTED: Partial<Record<Key, (r: ApiRenter, sent: string) => boolean>> = {
  renter_type: (r, v) => partyType(r.renter_type) === v,
  legal_form: (r, v) => (r.legal_form ?? '') === v,
  tax_number: (r, v) => normalized(r.tax_number) === normalized(v),
  address_line1: (r, v) => (r.postal_address?.fields?.line1 ?? '') === v,
  address_locality: (r, v) => (r.postal_address?.fields?.locality ?? '') === v,
  company_name: (r, v) => (r.company_name ?? '') === v,
  registration_number: (r, v) => (r.registration_number ?? '') === v,
  contact_person_name: (r, v) => (r.contact_person_name ?? '') === v,
  employer_name: (r, v) => (r.employment_info?.employer_name ?? '') === v,
  job_title: (r, v) => (r.employment_info?.job_title ?? '') === v,
  emergency_name: (r, v) => (r.emergency_contact?.name ?? '') === v,
  emergency_phone: (r, v) => (r.emergency_contact?.phone ?? '') === v,
  emergency_relationship: (r, v) => (r.emergency_contact?.relationship ?? '') === v,
}

/** `{ fields }`, or `{}` to clear it. Region and postcode are for addresses abroad. */
export function postalAddressPayload(
  values: PostalFormValues,
  country: string,
  saved: Record<string, string> = {},
) {
  if (!ADDRESS_KEYS.some((key) => values[key])) return {}
  const abroad = !!values.address_country && values.address_country !== country
  const fields = Object.entries({
    ...saved,
    kind: values.address_kind || saved.kind || '',
    line1: values.address_line1.trim(),
    line2: values.address_line2.trim(),
    locality: values.address_locality.trim(),
    region: abroad ? values.address_region.trim() : '',
    postal_code: abroad ? values.address_postal_code.trim() : '',
    country: abroad ? values.address_country : '',
  }).filter(([, value]) => value)
  return { fields: Object.fromEntries(fields) }
}

export type PostalFormValues = Record<
  (typeof ADDRESS_KEYS)[number] | 'address_country' | 'address_kind',
  string
>

/** A saved address as the form's inputs. */
export function postalFormValues(renter: ApiRenter): PostalFormValues {
  const address = renter.postal_address?.fields
  return {
    address_kind: address?.kind ?? '',
    address_line1: address?.line1 ?? '',
    address_line2: address?.line2 ?? '',
    address_locality: address?.locality ?? '',
    address_region: address?.region ?? '',
    address_postal_code: address?.postal_code ?? '',
    address_country: address?.country ?? '',
  }
}

/** The documented body, plus what the old app also sends, only where it changed. */
function detailsPayload(
  renter: ApiRenter,
  values: RenterEditValues,
  changed: Set<Key>,
  country: string,
) {
  const emergency = {
    emergency_name: 'emergency_contact_name',
    emergency_phone: 'emergency_contact_phone',
    emergency_relationship: 'emergency_contact_relationship',
  } as const
  const person = isPersonType(values.renter_type)
  return {
    ...toUpdateRenterPayload(values),
    ...(changed.has('renter_type') ? { renter_type: values.renter_type } : {}),
    // Only organisations have a legal form: becoming a person clears it.
    ...(changed.has('legal_form') || (person && changed.has('renter_type') && renter.legal_form)
      ? { legal_form: person ? '' : values.legal_form }
      : {}),
    ...(changed.has('tax_number') ? { tax_number: normalized(values.tax_number) } : {}),
    ...([...ADDRESS_KEYS, 'address_country' as const, 'address_kind' as const].some((key) =>
      changed.has(key),
    )
      ? {
          postal_address: postalAddressPayload(values, country, renter.postal_address?.fields),
        }
      : {}),
    ...Object.fromEntries(
      (Object.keys(emergency) as (keyof typeof emergency)[])
        .filter((key) => changed.has(key))
        .map((key) => [emergency[key], values[key]]),
    ),
  }
}

/** The changed fields among `keys` that the renter does not read back as sent. */
async function notKept(id: string, keys: Key[], values: RenterEditValues) {
  const check = keys.filter((key) => UNDOCUMENTED[key])
  if (!check.length) return []
  // The save went through: a failed re-read must not report it as failed.
  const after = await getRenterDetail(id).catch(() => null)
  return after ? check.filter((key) => !UNDOCUMENTED[key]!(after, values[key])) : []
}

export interface EditContext {
  currency: string
  /** The agency's country, ISO 3166-1 alpha-2. */
  country: string
}

/** Saves one step. Returns the changed fields the server did not keep. */
export async function saveStep(
  step: EditStep,
  renter: ApiRenter,
  values: RenterEditValues,
  changed: Set<Key>,
  { currency, country }: EditContext,
): Promise<Key[]> {
  const id = renter.id
  if (step === 'details') {
    await updateRenter(id, detailsPayload(renter, values, changed, country))
    return notKept(
      id,
      EDIT_STEPS.details.filter((key) => changed.has(key)),
      values,
    )
  }
  // Without contract type and start date, the documented endpoint refuses the
  // record: employer and job title then go with the details, as in the old app.
  if (step === 'employment' && !(values.employment_type && values.start_date)) {
    await updateRenter(id, {
      ...detailsPayload(renter, values, new Set(), country),
      ...(changed.has('employer_name') ? { employer_name: values.employer_name } : {}),
      ...(changed.has('job_title') ? { job_title: values.job_title } : {}),
    })
    return notKept(
      id,
      EDIT_STEPS.employment.filter((key) => changed.has(key)),
      values,
    )
  }
  if (step === 'identity') {
    await updateRenterIdentity(
      id,
      toIdentityPayload({
        government_id_type: values.id_type as (typeof ID_TYPES)[number],
        government_id: values.id_number,
        nationality: '',
        place_of_birth: '',
      }),
    )
  } else if (step === 'employment') {
    // The endpoint replaces the record: what the form does not show is sent back.
    const job = renter.employment_info
    await setRenterEmployment(
      id,
      toEmploymentPayload({
        employer_name: values.employer_name,
        job_title: values.job_title,
        employment_type: values.employment_type as (typeof EMPLOYMENT_TYPES)[number],
        start_date: values.start_date,
        employer_contact: job?.employer_contact ?? '',
        employer_address: job?.employer_address ?? '',
        years_employed: String(job?.years_employed ?? ''),
        is_current_job: job?.is_current_job ?? true,
      }),
    )
  } else {
    const bank = renter.bank_info
    await setRenterFinancial(
      id,
      toFinancialPayload(
        {
          monthly_income: values.monthly_income,
          credit_score: String(renter.credit_score || ''),
          bank_name: bank?.bank_name ?? '',
          account_type: (bank?.account_type ?? '') as '',
          account_exists: bank?.account_exists ?? false,
        },
        currency,
      ),
    )
  }
  return []
}
