/**
 * Pure rules of the owner creation wizard: the form shape, what a category change discards, how the
 * owner is named on documents, and the request sent to the API. No Vue and no I/O, so the rules are
 * unit-tested directly.
 */
import { withSalutation } from '@/utils/salutation'
import { isNaturalPersonCategory, normalizePartyCategory } from '@/utils/partyCategory'
import type { PostalAddress } from '@/utils/postalAddress'
import type { CreateOwnerRequest, OwnerType } from '@/stores/owner'

export const SUCCESSION_CATEGORY = 'succession'

/** Categories shown as cards; every other offered category goes under "More types". */
export const CARD_CATEGORIES = ['individual', 'individual_enterprise', 'company'] as const

/** How a payout account receives money; maps to the API's account_type ('bank' | 'mobile_money' | 'other'). */
export type PayoutMethod = 'bank' | 'mobile_money' | 'other'

/**
 * A payout account as entered in the drawer. `bankName` is the bank for a bank transfer, the provider for
 * mobile money and the method's name for another method; `accountNumber` is the account number / RIB, or the
 * recipient's number in E.164 for mobile money.
 */
export interface BankAccountDraft {
  method: PayoutMethod
  bankName: string
  accountHolderName: string
  accountNumber: string
  /** Optional name that helps staff recognise the destination ("Main account"). */
  label: string
  currency: string
  isPrimary: boolean
}

export interface OwnerWizardForm {
  ownerType: string
  salutation: string
  firstName: string
  lastName: string
  /** Company name, or the estate label for a succession. */
  companyName: string
  /** Optional curated short name for organisations and estates; '' = derived from the legal name. */
  displayName: string
  managerSalutation: string
  /** Capacity of the legal representative (code from the country pack, e.g. gerant); '' = not given. */
  managerCapacity: string
  /** Legal representative (organisations), estate representative (succession), designated contact (persons). */
  managerName: string
  email: string
  phone: string
  secondaryPhone: string
  legalForm: string
  taxpayerSubcategory: string
  nationalId: string
  passportNumber: string
  taxId: string
  deceasedSalutation: string
  deceasedName: string
  /** YYYY-MM-DD, '' when unknown. */
  deathDate: string
  heirCount: string
  /** Postal address (boite postale); null when the country does not ask for it or it was left empty. */
  postalAddress: PostalAddress | null
  /** "Provide address later": the address stays pending. */
  postalDeferred: boolean
  sendInvitation: boolean
  bankAccounts: BankAccountDraft[]
}

export function emptyBankAccount(): BankAccountDraft {
  return {
    method: 'bank',
    bankName: '',
    accountHolderName: '',
    accountNumber: '',
    label: '',
    currency: '',
    isPrimary: false,
  }
}

/** The body fields of the payout-account API for a draft (only what the chosen method carries). */
export function payoutAccountBody(account: BankAccountDraft) {
  return {
    accountType: account.method,
    accountHolderName: account.accountHolderName.trim(),
    bankName: account.bankName.trim(),
    accountNumber: account.accountNumber.trim(),
    label: account.label.trim() || undefined,
    currency: account.currency || undefined,
    isPrimary: account.isPrimary,
  }
}

export function createEmptyForm(): OwnerWizardForm {
  return {
    ownerType: 'individual',
    salutation: '',
    firstName: '',
    lastName: '',
    companyName: '',
    displayName: '',
    managerSalutation: '',
    managerCapacity: '',
    managerName: '',
    email: '',
    phone: '',
    secondaryPhone: '',
    legalForm: '',
    taxpayerSubcategory: '',
    nationalId: '',
    passportNumber: '',
    taxId: '',
    deceasedSalutation: '',
    deceasedName: '',
    deathDate: '',
    heirCount: '',
    postalAddress: null,
    postalDeferred: false,
    sendInvitation: false,
    bankAccounts: [],
  }
}

export type CategoryKind = 'person' | 'organization' | 'estate'

export function categoryKind(code?: string | null): CategoryKind {
  const c = normalizePartyCategory(code)
  if (c === SUCCESSION_CATEGORY) return 'estate'
  return isNaturalPersonCategory(c) ? 'person' : 'organization'
}

/** Groups of entered details a category change can discard (each maps to a wizard.lost.* label). */
export type LostGroup =
  | 'person'
  | 'organization'
  | 'legalForm'
  | 'representative'
  | 'designatedContact'
  | 'identification'
  | 'deceased'

const filled = (...values: Array<string | undefined>): boolean => values.some((v) => !!v && v.trim() !== '')

/** The details that changing to `to` would discard from what is already entered. */
export function detailsLostOnCategoryChange(form: OwnerWizardForm, to: string): LostGroup[] {
  const from = categoryKind(form.ownerType)
  const next = categoryKind(to)
  const lost: LostGroup[] = []
  const personFilled = filled(form.firstName, form.lastName, form.salutation)
  const orgNameFilled = filled(form.companyName)
  const contactFilled = filled(form.managerName, form.managerSalutation)
  const idFilled = filled(form.nationalId, form.passportNumber)
  const legalFormFilled = filled(form.legalForm, form.taxpayerSubcategory)
  const deceasedFilled = filled(form.deceasedName, form.deceasedSalutation, form.deathDate, form.heirCount)

  if (from === 'person' && next !== 'person') {
    if (personFilled) lost.push('person')
    if (contactFilled) lost.push('designatedContact')
    if (idFilled) lost.push('identification')
  }
  if (from !== 'person' && next === 'person') {
    if (orgNameFilled) lost.push('organization')
    if (legalFormFilled) lost.push('legalForm')
    if (contactFilled) lost.push('representative')
    if (idFilled) lost.push('identification')
  }
  if (from === 'organization' && next === 'estate' && legalFormFilled) lost.push('legalForm')
  if (from === 'estate' && next !== 'estate' && deceasedFilled) lost.push('deceased')
  return lost
}

/** Apply a category change in place: discards what no longer applies and keeps the shared contact details. */
export function applyCategoryChange(form: OwnerWizardForm, to: string): void {
  const from = categoryKind(form.ownerType)
  const next = categoryKind(to)
  if (from === 'person' && next !== 'person') {
    form.firstName = ''
    form.lastName = ''
    form.salutation = ''
    form.managerName = ''
    form.managerSalutation = ''
    form.managerCapacity = ''
    form.nationalId = ''
    form.passportNumber = ''
  }
  if (from !== 'person' && next === 'person') {
    form.companyName = ''
    form.displayName = ''
    form.legalForm = ''
    form.taxpayerSubcategory = ''
    form.managerName = ''
    form.managerSalutation = ''
    form.managerCapacity = ''
    form.nationalId = ''
    form.passportNumber = ''
  }
  if (next === 'estate') {
    form.managerCapacity = ''
    form.legalForm = ''
    form.taxpayerSubcategory = ''
  }
  if (from === 'estate' && next !== 'estate') {
    form.deceasedName = ''
    form.deceasedSalutation = ''
    form.deathDate = ''
    form.heirCount = ''
  }
  form.ownerType = to
}

/** Switching the legal form away from one that has kinds removes the kind from the record. */
export function applyLegalFormChange(form: OwnerWizardForm, legalForm: string): void {
  if (legalForm !== form.legalForm) form.taxpayerSubcategory = ''
  form.legalForm = legalForm
}

type Translate = (key: string, params?: Record<string, unknown>) => string

/** The owner as named on screen: a person with their title, an organisation by its name. */
export function ownerDisplayName(form: OwnerWizardForm, t: Translate): string {
  if (categoryKind(form.ownerType) === 'person') {
    const name = [form.firstName, form.lastName].map((s) => s.trim()).filter(Boolean).join(' ')
    return withSalutation(form.salutation, name, t)
  }
  return form.companyName.trim()
}

/** The representative as named on documents ("Ms Aya Koné"). */
export function representativeDisplayName(form: OwnerWizardForm, t: Translate): string {
  return withSalutation(form.managerSalutation, form.managerName.trim(), t)
}

/** How documents name the owner: "SCI Les Palmiers, represented by Ms Aya Koné". */
export function documentOwnerName(form: OwnerWizardForm, t: Translate): string {
  const owner = ownerDisplayName(form, t)
  const rep = representativeDisplayName(form, t)
  if (categoryKind(form.ownerType) === 'person' || !owner || !rep) return owner
  return t('owner.create.wizard.preview.represented', { owner, representative: rep })
}

/** Initials of the owner's name for the avatar. */
export function initialsOf(name: string): string {
  const words = name.split(/\s+/).filter((w) => /\p{L}/u.test(w))
  const letters = words.slice(0, 2).map((w) => (w.match(/\p{L}/u)?.[0] ?? '').toUpperCase())
  return letters.join('') || '?'
}

/** The tax number shown masked: only the last four characters remain. */
export function maskTaxNumber(value: string): string {
  const v = value.trim()
  if (!v) return ''
  return `••••${v.slice(-4)}`
}

/** The request the store turns into the API body. Fields that do not apply to the category are blank. */
export function buildCreateRequest(form: OwnerWizardForm): CreateOwnerRequest {
  const kind = categoryKind(form.ownerType)
  const person = kind === 'person'
  const estate = kind === 'estate'
  return {
    email: form.email.trim(),
    firstName: person ? form.firstName.trim() : '',
    lastName: person ? form.lastName.trim() : '',
    companyName: person ? '' : form.companyName.trim(),
    displayName: person ? '' : form.displayName.trim(),
    managerName: form.managerName.trim(),
    salutation: person ? form.salutation : '',
    managerSalutation: form.managerSalutation,
    managerCapacity: kind === 'organization' && form.managerName.trim() ? form.managerCapacity : '',
    phone: form.phone,
    secondaryPhone: form.secondaryPhone,
    ownerType: form.ownerType as OwnerType,
    legalForm: person || estate ? '' : form.legalForm,
    taxpayerSubcategory: person || estate || !form.legalForm ? '' : form.taxpayerSubcategory,
    sendInvitation: form.sendInvitation,
    passportNumber: form.passportNumber.trim(),
    nationalId: form.nationalId.trim(),
    taxId: form.taxId,
    postalAddress: form.postalDeferred ? null : form.postalAddress,
  }
}

export interface SuccessionBody {
  deceased_salutation?: string
  deceased_name?: string
  death_date?: string
  heir_count?: number
}

/** The succession details to save after creation; null when nothing was filled in. */
export function buildSuccessionBody(form: OwnerWizardForm): SuccessionBody | null {
  if (categoryKind(form.ownerType) !== 'estate') return null
  const body: SuccessionBody = {}
  if (form.deceasedSalutation) body.deceased_salutation = form.deceasedSalutation
  if (form.deceasedName.trim()) body.deceased_name = form.deceasedName.trim()
  if (form.deathDate) body.death_date = form.deathDate
  const heirs = parseInt(form.heirCount, 10)
  if (Number.isFinite(heirs) && heirs > 0) body.heir_count = heirs
  return Object.keys(body).length ? body : null
}

// ---------------------------------------------------------------------------------------------
// Draft storage
// ---------------------------------------------------------------------------------------------

export interface OwnerDraft {
  version: 1
  savedAt: string
  step: number
  form: Partial<OwnerWizardForm>
}

export function draftStorageKey(tenantId?: string | null, userId?: string | null): string {
  return `maagi:owner-create-draft:${tenantId || 'no-tenant'}:${userId || 'no-user'}`
}

/**
 * What a draft keeps. Bank accounts and identity document numbers are sensitive and never written to the
 * browser's storage; a draft never carries a request to invite.
 */
export function sanitizeForDraft(form: OwnerWizardForm): Partial<OwnerWizardForm> {
  const { bankAccounts: _bank, nationalId: _nid, passportNumber: _pp, sendInvitation: _inv, ...rest } = form
  return rest
}

/** Whether the form holds anything the person typed or chose beyond the starting state. */
export function isFormDirty(form: OwnerWizardForm): boolean {
  return JSON.stringify(form) !== JSON.stringify(createEmptyForm())
}

export function readDraft(key: string): OwnerDraft | null {
  try {
    const raw = localStorage.getItem(key)
    if (!raw) return null
    const parsed = JSON.parse(raw) as OwnerDraft
    if (parsed?.version !== 1 || typeof parsed.form !== 'object' || parsed.form === null) return null
    return parsed
  } catch {
    return null
  }
}

export function writeDraft(key: string, form: OwnerWizardForm, step: number, now: Date = new Date()): boolean {
  try {
    const draft: OwnerDraft = { version: 1, savedAt: now.toISOString(), step, form: sanitizeForDraft(form) }
    localStorage.setItem(key, JSON.stringify(draft))
    return true
  } catch {
    return false
  }
}

export function clearDraft(key: string): void {
  try {
    localStorage.removeItem(key)
  } catch {
    // Storage can be blocked; there is nothing to clear then.
  }
}

/** A form made of the starting state overlaid with what a draft kept. */
export function formFromDraft(draft: OwnerDraft): OwnerWizardForm {
  const base = createEmptyForm()
  const saved = draft.form
  for (const key of Object.keys(base) as Array<keyof OwnerWizardForm>) {
    if (key === 'bankAccounts' || key === 'sendInvitation') continue
    if (key === 'postalDeferred') {
      base.postalDeferred = saved.postalDeferred === true
      continue
    }
    if (key === 'postalAddress') {
      const pa = saved.postalAddress
      if (pa && typeof pa === 'object' && pa.fields) base.postalAddress = pa
      continue
    }
    const value = saved[key]
    if (typeof value === 'string') (base[key] as string) = value
  }
  return base
}
