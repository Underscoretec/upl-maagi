import { isPersonOwner, type CreateOwnerPayload, type OwnerType } from '../types'
import type { OwnerWizardInput, OwnerWizardValues } from './schema'

/**
 * The owner creation wizard's rules (as maagi-ui's features/owners/utils/ownerWizard.ts):
 * what each kind of owner asks, what a type change drops, how documents name
 * the owner, and the requests sent once the owner is created. No Vue here.
 */

/** Person (individual, sole proprietor), estate (succession) or organisation (every other type). */
export type OwnerKind = 'person' | 'organization' | 'estate'

export function ownerKind(type?: string | null): OwnerKind {
  if (type === 'succession') return 'estate'
  return isPersonOwner(type) ? 'person' : 'organization'
}

/** Shown as cards; every other type of the agency's country goes under "More types". */
export const CARD_TYPES = ['individual', 'individual_enterprise', 'company'] as const

/** The wizard's steps, in order, with the fields each one checks before going on. */
export const WIZARD_STEPS = ['details', 'documents', 'review'] as const
export type WizardStep = (typeof WIZARD_STEPS)[number]

export const STEP_FIELDS: Record<WizardStep, (keyof OwnerWizardInput)[]> = {
  details: [
    'owner_type',
    'salutation',
    'first_name',
    'last_name',
    'company_name',
    'display_name',
    'legal_form',
    'manager_salutation',
    'manager_name',
    'manager_capacity',
    'deceased_name',
    'death_date',
    'heir_count',
    'email',
    'phone',
    'secondary_phone',
    'address_kind',
    'address_line1',
    'address_line2',
    'address_locality',
    'address_region',
    'address_postal_code',
  ],
  documents: ['national_id', 'passport_number', 'tax_id'],
  review: ['email'],
}

/** Groups of entered details a type change would drop (each has a label). */
export type LostGroup =
  | 'person'
  | 'organization'
  | 'legalForm'
  | 'representative'
  | 'designatedContact'
  | 'identification'
  | 'deceased'

const filled = (...values: (string | undefined)[]) => values.some((v) => !!v?.trim())

/** What changing the type to `to` would drop from what is already typed. */
export function detailsLostOnTypeChange(form: OwnerWizardInput, to: string): LostGroup[] {
  const from = ownerKind(form.owner_type)
  const next = ownerKind(to)
  const lost: LostGroup[] = []
  const contact = filled(form.manager_name, form.manager_salutation)
  const ids = filled(form.national_id, form.passport_number)
  if (from === 'person' && next !== 'person') {
    if (filled(form.first_name, form.last_name, form.salutation)) lost.push('person')
    if (contact) lost.push('designatedContact')
    if (ids) lost.push('identification')
  }
  if (from !== 'person' && next === 'person') {
    if (filled(form.company_name, form.display_name)) lost.push('organization')
    if (filled(form.legal_form)) lost.push('legalForm')
    if (contact) lost.push('representative')
    if (ids) lost.push('identification')
  }
  if (from === 'organization' && next === 'estate' && filled(form.legal_form)) {
    lost.push('legalForm')
  }
  if (from === 'estate' && next !== 'estate') {
    if (filled(form.deceased_name, form.deceased_salutation, form.death_date, form.heir_count)) {
      lost.push('deceased')
    }
  }
  return lost
}

/** The values a type change clears (the shared contact details stay). */
export function clearedOnTypeChange(from: string, to: string): Partial<OwnerWizardInput> {
  const a = ownerKind(from)
  const b = ownerKind(to)
  const cleared: Partial<OwnerWizardInput> = {}
  const contact = { manager_name: '', manager_salutation: '', manager_capacity: '' } as const
  if (a === 'person' && b !== 'person') {
    Object.assign(cleared, { first_name: '', last_name: '', salutation: '' }, contact)
    Object.assign(cleared, { national_id: '', passport_number: '' })
  }
  if (a !== 'person' && b === 'person') {
    Object.assign(cleared, { company_name: '', display_name: '', legal_form: '' }, contact)
    Object.assign(cleared, { national_id: '', passport_number: '' })
  }
  if (b === 'estate') Object.assign(cleared, { manager_capacity: '', legal_form: '' })
  if (a === 'estate' && b !== 'estate') {
    Object.assign(cleared, {
      deceased_name: '',
      deceased_salutation: '',
      death_date: '',
      heir_count: '',
    })
  }
  return cleared
}

type Translate = (key: string, params?: Record<string, unknown>) => string

/** "Mr Rohan Mehta", or the name alone without a salutation. */
export function withSalutation(salutation: string, name: string, t: Translate) {
  const title = salutation ? t(`owners.salutations.${salutation}`) : ''
  return [title, name.trim()].filter(Boolean).join(' ')
}

/** The owner as shown on screen: a person with their title, an organisation by its name. */
export function wizardOwnerName(form: OwnerWizardInput, t: Translate) {
  if (ownerKind(form.owner_type) === 'person') {
    const name = [form.first_name, form.last_name].map((s) => s.trim()).filter(Boolean).join(' ')
    return withSalutation(form.salutation, name, t)
  }
  return form.company_name.trim()
}

/** How documents name the owner: "Mehta & Sons, represented by Mr Rohan Mehta". */
export function documentOwnerName(form: OwnerWizardInput, t: Translate) {
  const owner = wizardOwnerName(form, t)
  const representative = withSalutation(form.manager_salutation, form.manager_name, t)
  if (ownerKind(form.owner_type) === 'person' || !owner || !representative) return owner
  return t('owners.wizard.preview.represented', { owner, representative })
}

const value = (s: string) => s.trim() || undefined

/** The POST /owners body: only the fields of the owner's kind; empty ones left out. */
export function toWizardOwnerPayload(form: OwnerWizardValues): CreateOwnerPayload {
  const kind = ownerKind(form.owner_type)
  const person = kind === 'person'
  const address =
    form.postal_later || !form.address_line1.trim()
      ? undefined
      : {
          fields: Object.fromEntries(
            Object.entries({
              kind: form.address_kind,
              line1: form.address_line1,
              line2: form.address_line2,
              locality: form.address_locality,
              region: form.address_region,
              postal_code: form.address_postal_code,
            })
              .map(([k, v]) => [k, v.trim()])
              .filter(([, v]) => v),
          ),
        }
  return {
    owner_type: form.owner_type as OwnerType,
    status: 'active',
    email: form.email.trim(),
    ...(person
      ? {
          first_name: form.first_name.trim(),
          last_name: form.last_name.trim(),
          salutation: value(form.salutation),
        }
      : {
          company_name: form.company_name.trim(),
          display_name: value(form.display_name),
        }),
    ...(kind === 'organization' ? { legal_form: value(form.legal_form) } : {}),
    manager_name: value(form.manager_name),
    manager_salutation: form.manager_name.trim() ? value(form.manager_salutation) : undefined,
    manager_capacity:
      kind === 'organization' && form.manager_name.trim() ? value(form.manager_capacity) : undefined,
    phone: value(form.phone),
    secondary_phone: value(form.secondary_phone),
    ...(address ? { postal_address: address } : {}),
    national_id: value(form.national_id),
    passport_number: value(form.passport_number),
    tax_id: form.tax_id.trim() ? form.tax_id.trim().toUpperCase() : undefined,
    send_invitation: form.send_invitation,
  }
}

/** PUT /owners/{id}/succession after an estate is created; null when nothing was given. */
export function toSuccessionPayload(form: OwnerWizardValues) {
  if (ownerKind(form.owner_type) !== 'estate') return null
  const body: Record<string, string | number> = {}
  if (form.deceased_salutation) body.deceased_salutation = form.deceased_salutation
  if (form.deceased_name.trim()) body.deceased_name = form.deceased_name.trim()
  if (form.death_date) body.death_date = form.death_date
  const heirs = Number.parseInt(form.heir_count, 10)
  if (Number.isFinite(heirs) && heirs > 0) body.heir_count = heirs
  return Object.keys(body).length ? body : null
}
