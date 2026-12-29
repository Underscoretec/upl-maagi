/**
 * Pure rules of the owner edit page: the stored owner as the wizard's form, the legacy flat address as a postal
 * address, and the update request holding only what changed. No Vue and no I/O, so the rules are unit-tested.
 */
import type { Owner, OwnerType, UpdateOwnerRequest } from '@/stores/owner'
import type { PostalAddress } from '@/utils/postalAddress'
import { createEmptyForm, categoryKind, type OwnerWizardForm } from './ownerWizard'

/** How the agency's owner can manage the tax (DB values). */
export const TAX_MANAGEMENT_VALUES = ['owner', 'agency', 'exempt'] as const
/** The ways a default commission is set (DB values). */
export const COMMISSION_TYPE_VALUES = ['percentage', 'fixed', 'tiered'] as const

export interface OwnerEditForm extends OwnerWizardForm {
  status: string
  verificationStatus: string
  taxManagementPreference: string
  defaultCommissionType: string
  defaultCommissionValue: number | null
  profession: string
  nationality: string
  dateOfBirth: string
  placeOfBirth: string
}

/** What lives outside the owner record: the representative's capacity, the tax profile's kind. */
export interface OwnerEditContext {
  capacity: string
  taxpayerSubcategory: string
  /** ISO country of the agency; an address in another country is stored with its country. */
  agencyCountry: string
  /** Prints the parts of a postal address (the country's template). */
  formatLine?: (fields: Record<string, string>) => string
  /** Reads a one-line street into postal fields (the country pack's `parse`); null when it does not read. */
  parseStreet?: (street: string) => Record<string, string> | null
}

/**
 * The postal address a legacy flat address stands for: a street address with the street as line 1 and the
 * city as the locality (and the region and postal code when it is abroad). Null when nothing was stored.
 */
export function legacyAddressToPostal(address: Owner['address'], ctx: Pick<OwnerEditContext, 'agencyCountry' | 'formatLine' | 'parseStreet'>): PostalAddress | null {
  if (!address) return null
  const street = (address.street ?? '').trim()
  const city = (address.city ?? '').trim()
  if (!street && !city) return null
  const country = (address.country ?? '').trim().toUpperCase()
  // Only an ISO code can say the address is abroad; a country written out ("Côte d'Ivoire") says nothing.
  const abroad = /^[A-Z]{2}$/.test(country) && !!ctx.agencyCountry && country !== ctx.agencyCountry.toUpperCase()
  // A one-line post office box the pack can read becomes a PO box.
  const parsed = street ? ctx.parseStreet?.(street) : null
  if (parsed && !abroad) return { fields: parsed, line: ctx.formatLine ? ctx.formatLine(parsed) : [street, city].filter(Boolean).join('\n') }
  const fields: Record<string, string> = { kind: 'street' }
  if (street) fields.line1 = street
  if (city) fields.locality = city
  if (abroad) {
    fields.country = country
    if ((address.region ?? '').trim()) fields.region = address.region!.trim()
    if ((address.postalCode ?? '').trim()) fields.postal_code = address.postalCode!.trim()
  }
  return { fields, line: ctx.formatLine ? ctx.formatLine(fields) : [street, city].filter(Boolean).join('\n') }
}

/** The stored owner as the form the page edits. Identity documents and the tax number stay blank ("keep"). */
export function ownerToEditForm(owner: Owner, ctx: OwnerEditContext): OwnerEditForm {
  const base = createEmptyForm()
  const postal = owner.postalAddress
    ? { ...owner.postalAddress, fields: { ...owner.postalAddress.fields } }
    : legacyAddressToPostal(owner.address, ctx)
  return {
    ...base,
    ownerType: owner.ownerType || 'individual',
    salutation: owner.salutation || '',
    firstName: owner.firstName || '',
    lastName: owner.lastName || '',
    companyName: owner.companyName || '',
    displayName: owner.displayName || '',
    managerSalutation: owner.managerSalutation || '',
    managerCapacity: ctx.capacity || owner.managerCapacity || '',
    managerName: owner.managerName || '',
    email: owner.email || '',
    phone: owner.phone || '',
    secondaryPhone: owner.secondaryPhone || '',
    legalForm: owner.legalForm || '',
    taxpayerSubcategory: ctx.taxpayerSubcategory || '',
    postalAddress: postal,
    status: owner.status || 'active',
    verificationStatus: owner.verificationStatus || '',
    taxManagementPreference: owner.taxInfo?.taxManagementPreference || '',
    defaultCommissionType: owner.taxInfo?.defaultCommissionType || '',
    defaultCommissionValue: owner.taxInfo?.defaultCommissionValue ?? null,
    profession: owner.profession || '',
    nationality: owner.nationality || '',
    dateOfBirth: owner.dateOfBirth ? owner.dateOfBirth.slice(0, 10) : '',
    placeOfBirth: owner.placeOfBirth || '',
  }
}

/** The address as it prints, plus its kind and country, so a change of either alone still saves. */
export function postalSignature(pa: PostalAddress | null | undefined, format: (fields: Record<string, string>) => string): string {
  return pa ? `${pa.fields.kind ?? ''}|${pa.fields.country ?? ''}|${format(pa.fields)}` : ''
}

export interface UpdateInputs {
  form: OwnerEditForm
  original: Owner
  ctx: OwnerEditContext
  capacityAvailable: boolean
  asksPostalAddress: boolean
  formatPostal: (fields: Record<string, string>) => string
  removeTaxNumber: boolean
  taxNumber: string
  originalSubcategory: string
}

/** The request holding only what differs from the stored owner. */
export function buildOwnerUpdate(input: UpdateInputs): UpdateOwnerRequest {
  const { form, original } = input
  const out: UpdateOwnerRequest = {}
  const kind = categoryKind(form.ownerType)
  const person = kind === 'person'
  const originalType = original.ownerType || 'individual'

  if (form.ownerType !== originalType) {
    out.ownerType = form.ownerType as OwnerType
    // The names the new type needs go with it.
    if (person) {
      out.firstName = form.firstName
      out.lastName = form.lastName
      out.salutation = form.salutation
    } else {
      out.companyName = form.companyName
      out.managerName = form.managerName
      out.managerSalutation = form.managerSalutation
      if (form.managerCapacity) out.managerCapacity = form.managerCapacity
    }
  }

  const legalForm = kind === 'organization' ? form.legalForm : ''
  if (legalForm !== (original.legalForm || '')) out.legalForm = legalForm

  const same = <K extends 'firstName' | 'lastName' | 'companyName' | 'managerName' | 'salutation' | 'managerSalutation'>(key: K) => {
    if (form[key] !== (original[key] || '')) out[key] = form[key]
  }
  same('firstName'); same('lastName'); same('companyName'); same('managerName'); same('salutation'); same('managerSalutation')
  // The display name belongs to organisations and estates; a person's is derived.
  if (!person && form.displayName !== (original.displayName || '')) out.displayName = form.displayName

  if (input.capacityAvailable && !person && form.managerCapacity !== input.ctx.capacity) out.managerCapacity = form.managerCapacity
  if (form.email !== original.email) out.email = form.email
  if (form.phone !== (original.phone || '')) out.phone = form.phone
  if (form.secondaryPhone !== (original.secondaryPhone || '')) out.secondaryPhone = form.secondaryPhone

  // The legacy flat address was shown as the postal address, so an unsaved legacy address counts as a change.
  if (input.asksPostalAddress && !form.postalDeferred) {
    const before = original.postalAddress ?? null
    if (postalSignature(form.postalAddress, input.formatPostal) !== postalSignature(before, input.formatPostal)) {
      out.postalAddress = form.postalAddress
    }
  }

  if (form.status !== original.status) out.status = form.status
  if (form.verificationStatus !== (original.verificationStatus || '')) out.verificationStatus = form.verificationStatus
  for (const key of ['profession', 'nationality', 'placeOfBirth'] as const) {
    if (form[key] !== (original[key] || '')) out[key] = form[key]
  }
  if (form.dateOfBirth !== (original.dateOfBirth ? original.dateOfBirth.slice(0, 10) : '')) out.dateOfBirth = form.dateOfBirth

  // Identity documents: only a typed value is sent; blank keeps the stored one.
  if (form.passportNumber.trim()) out.passportNumber = form.passportNumber.trim()
  if (form.nationalId.trim()) out.nationalId = form.nationalId.trim()

  // The kind of the legal form (tax profile subcategory).
  const subcategory = kind === 'organization' && form.legalForm ? form.taxpayerSubcategory : ''
  if (subcategory !== input.originalSubcategory) out.taxpayerSubcategory = subcategory
  // Tax number: a typed value replaces it, "" removes it, omitted keeps it.
  if (input.removeTaxNumber) out.taxId = ''
  else if (input.taxNumber.trim()) out.taxId = input.taxNumber

  // Tax management and the default commission, sent field by field so one never wipes the other.
  const before = original.taxInfo ?? {}
  const tax: NonNullable<UpdateOwnerRequest['taxInfo']> = {}
  if (form.taxManagementPreference && form.taxManagementPreference !== (before.taxManagementPreference || '')) {
    tax.taxManagementPreference = form.taxManagementPreference
  }
  if (form.defaultCommissionType && form.defaultCommissionType !== (before.defaultCommissionType || '')) {
    tax.defaultCommissionType = form.defaultCommissionType
  }
  const value = form.defaultCommissionValue
  if (form.defaultCommissionType && value !== null && value !== undefined && value !== (before.defaultCommissionValue ?? null)) {
    tax.defaultCommissionValue = Number(value)
  }
  if (Object.keys(tax).length) out.taxInfo = tax

  return out
}
