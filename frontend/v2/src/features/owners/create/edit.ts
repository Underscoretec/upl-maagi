import type { ApiOwner, OwnerSuccessionCase, SuccessionDetailsPayload, UpdateOwnerPayload } from '../types'
import { EMPTY_WIZARD, type OwnerWizardInput, type OwnerWizardValues } from './schema'
import { ownerKind } from './wizard'

/**
 * Editing an owner with the wizard's fields (as maagi-ui's utils/ownerEdit.ts):
 * the form's starting values, and a PUT body holding only what changed.
 * No Vue here.
 */

/** What is kept outside the owner record. */
export interface OwnerEditContext {
  /** The primary legal representative's capacity (kept with the representatives). */
  capacity: string
  /** The estate's case, for the deceased's details. */
  succession: OwnerSuccessionCase | null
}

const SALUTATION = /^(mr|mrs|miss|dr|me|pr)$/
const salutation = (value?: string | null) =>
  (value && SALUTATION.test(value) ? value : '') as OwnerWizardInput['salutation']

/** Whether the owner has only the old flat address, shown as its postal address. */
export function hasLegacyAddressOnly(owner: ApiOwner) {
  return !owner.postal_address?.fields?.line1 && !!(owner.address?.street || owner.address?.city)
}

export function ownerToWizardValues(owner: ApiOwner, ctx: OwnerEditContext): OwnerWizardInput {
  const postal = owner.postal_address?.fields ?? {}
  const legacy = hasLegacyAddressOnly(owner) ? owner.address : null
  const c = ctx.succession
  return {
    ...EMPTY_WIZARD,
    owner_type: owner.owner_type || 'individual',
    salutation: salutation(owner.salutation),
    first_name: owner.first_name ?? '',
    last_name: owner.last_name ?? '',
    company_name: owner.company_name ?? '',
    display_name: owner.display_name ?? '',
    legal_form: owner.legal_form ?? '',
    manager_salutation: salutation(owner.manager_salutation),
    manager_name: owner.manager_name ?? '',
    manager_capacity: ctx.capacity,
    deceased_salutation: salutation(c?.deceased_salutation),
    deceased_name: c?.deceased_name ?? '',
    death_date: c?.death_date?.slice(0, 10) ?? '',
    heir_count: c?.heir_count ? String(c.heir_count) : '',
    email: owner.email ?? '',
    phone: owner.phone ?? '',
    secondary_phone: owner.secondary_phone ?? '',
    address_kind: postal.kind || (legacy ? 'street' : 'po_box'),
    address_line1: postal.line1 ?? legacy?.street ?? '',
    address_line2: postal.line2 ?? '',
    address_locality: postal.locality ?? legacy?.city ?? '',
    address_region: postal.region ?? '',
    address_postal_code: postal.postal_code ?? legacy?.postal_code ?? '',
    status: owner.status || 'active',
  }
}

const POSTAL_KEYS = ['kind', 'line1', 'line2', 'locality', 'region', 'postal_code'] as const

function postalFields(form: OwnerWizardValues) {
  const values: Record<(typeof POSTAL_KEYS)[number], string> = {
    kind: form.address_kind,
    line1: form.address_line1,
    line2: form.address_line2,
    locality: form.address_locality,
    region: form.address_region,
    postal_code: form.address_postal_code,
  }
  return Object.fromEntries(
    POSTAL_KEYS.map((key) => [key, values[key].trim()] as const).filter(([, v]) => v),
  ) as Record<string, string>
}
const signature = (fields?: Record<string, string> | null) =>
  POSTAL_KEYS.map((key) => (fields?.[key] ?? '').trim()).join('|')
/** Stored parts the form does not show (the country, say): kept when the address is saved. */
const hiddenPostalParts = (owner: ApiOwner) =>
  Object.fromEntries(
    Object.entries(owner.postal_address?.fields ?? {}).filter(
      ([key, value]) => !(POSTAL_KEYS as readonly string[]).includes(key) && !!value,
    ),
  ) as Record<string, string>

export interface UpdateInputs {
  form: OwnerWizardValues
  /** The form's starting values. */
  initial: OwnerWizardInput
  owner: ApiOwner
  /** The country lists representative capacities (sent only then). */
  capacityAvailable: boolean
  /** The country asks owners for a postal address. */
  asksPostalAddress: boolean
}

/** The PUT /owners/{id} body: only what differs from what was loaded. */
export function toOwnerUpdate({ form, initial, owner, capacityAvailable, asksPostalAddress }: UpdateInputs) {
  const out: UpdateOwnerPayload = {}
  const kind = ownerKind(form.owner_type)
  const person = kind === 'person'
  const changed = (key: keyof OwnerWizardInput) =>
    String(form[key] ?? '').trim() !== String(initial[key] ?? '').trim()
  const typeChanged = form.owner_type !== initial.owner_type
  if (typeChanged) out.owner_type = form.owner_type

  if (person) {
    // The names a new type needs always go with it.
    if (typeChanged || changed('first_name')) out.first_name = form.first_name.trim()
    if (typeChanged || changed('last_name')) out.last_name = form.last_name.trim()
    if (typeChanged || changed('salutation')) out.salutation = form.salutation
  } else {
    if (typeChanged || changed('company_name')) out.company_name = form.company_name.trim()
    if (changed('display_name')) out.display_name = form.display_name.trim()
  }
  if (typeChanged || changed('manager_name')) out.manager_name = form.manager_name.trim()
  if (typeChanged || changed('manager_salutation')) out.manager_salutation = form.manager_salutation
  const legalForm = kind === 'organization' ? form.legal_form : ''
  if (legalForm !== (owner.legal_form ?? '')) out.legal_form = legalForm
  if (capacityAvailable && kind === 'organization' && changed('manager_capacity')) {
    out.manager_capacity = form.manager_capacity
  }

  if (changed('email')) out.email = form.email.trim()
  if (changed('phone')) out.phone = form.phone
  if (changed('secondary_phone')) out.secondary_phone = form.secondary_phone

  // An address shown from the old flat one is saved as the postal address.
  if (asksPostalAddress && !form.postal_later) {
    const fields = postalFields(form)
    // No line 1: no address (an untouched empty form only has its default kind).
    const next = fields.line1 ? fields : {}
    if (signature(next) !== signature(owner.postal_address?.fields)) {
      out.postal_address = fields.line1 ? { fields: { ...hiddenPostalParts(owner), ...fields } } : {}
    }
  }

  if (changed('status') && (form.status === 'active' || form.status === 'inactive')) {
    out.status = form.status
  }
  // A typed tax number replaces the stored one; blank keeps it.
  if (form.tax_id.trim()) out.tax_id = form.tax_id.trim().toUpperCase()
  return out
}

/**
 * The estate's deceased details that changed, or null when none did. A detail
 * that was saved and is now empty is sent empty (0 heirs), which clears it.
 */
export function successionUpdate(form: OwnerWizardValues, initial: OwnerWizardInput) {
  if (ownerKind(form.owner_type) !== 'estate') return null
  const body: SuccessionDetailsPayload = {}
  if (form.deceased_salutation !== (initial.deceased_salutation ?? '')) {
    body.deceased_salutation = form.deceased_salutation
  }
  if (form.deceased_name.trim() !== (initial.deceased_name ?? '').trim()) {
    body.deceased_name = form.deceased_name.trim()
  }
  if (form.death_date !== (initial.death_date ?? '')) body.death_date = form.death_date
  const heirs = heirCount(form.heir_count)
  if (heirs !== heirCount(initial.heir_count ?? '')) body.heir_count = heirs
  return Object.keys(body).length ? body : null
}

const heirCount = (value: string) => {
  const n = Number.parseInt(value, 10)
  return Number.isFinite(n) && n > 0 ? n : 0
}
