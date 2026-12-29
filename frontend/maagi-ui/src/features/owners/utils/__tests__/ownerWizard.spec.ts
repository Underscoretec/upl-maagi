import { beforeEach, describe, expect, it, vi } from 'vitest'
import { splitCategoryOptions } from '../ownerTypeCards'
import {
  applyCategoryChange,
  applyLegalFormChange,
  buildCreateRequest,
  buildSuccessionBody,
  createEmptyForm,
  detailsLostOnCategoryChange,
  documentOwnerName,
  draftStorageKey,
  formFromDraft,
  initialsOf,
  maskTaxNumber,
  readDraft,
  writeDraft,
  clearDraft,
} from '../ownerWizard'


function memoryStorage(throwOnSet = false) {
  const data = new Map<string, string>()
  return {
    getItem: (k: string) => data.get(k) ?? null,
    setItem: (k: string, v: string) => {
      if (throwOnSet) throw new Error('blocked')
      data.set(k, v)
    },
    removeItem: (k: string) => void data.delete(k),
    clear: () => data.clear(),
  }
}

const t = (key: string, params?: Record<string, unknown>) => {
  if (key === 'owner.create.wizard.preview.represented') return `${params?.owner}, represented by ${params?.representative}`
  if (key === 'salutation.short.mrs') return 'Ms'
  return key
}

describe('category cards and the More types menu', () => {
  const pack = [
    'individual', 'individual_enterprise', 'company', 'nonprofit', 'public_body', 'other_organization', 'succession',
  ].map((value) => ({ value, label: value }))

  it('puts the platform categories in cards and the rest in the menu, in pack order', () => {
    const { cards, more } = splitCategoryOptions(pack)
    expect(cards.map((c) => c.value)).toEqual(['individual', 'individual_enterprise', 'company'])
    expect(more.map((c) => c.value)).toEqual(['nonprofit', 'public_body', 'other_organization', 'succession'])
  })

  it('offers succession only where the pack lists it', () => {
    const { more } = splitCategoryOptions(pack.filter((o) => o.value !== 'succession'))
    expect(more.map((c) => c.value)).not.toContain('succession')
  })
})

describe('changing the category', () => {
  it('lists what a person to company change discards, only when it was filled', () => {
    const form = createEmptyForm()
    expect(detailsLostOnCategoryChange(form, 'company')).toEqual([])
    form.firstName = 'Aya'
    form.nationalId = 'CI123'
    expect(detailsLostOnCategoryChange(form, 'company')).toEqual(['person', 'identification'])
  })

  it('keeps the contact details and clears the rest', () => {
    const form = createEmptyForm()
    form.firstName = 'Aya'
    form.email = 'aya@example.test'
    form.phone = '+2250712345678'
    applyCategoryChange(form, 'company')
    expect(form.ownerType).toBe('company')
    expect(form.firstName).toBe('')
    expect(form.email).toBe('aya@example.test')
    expect(form.phone).toBe('+2250712345678')
  })

  it('clears the legal form when the owner becomes an estate and the deceased when it stops being one', () => {
    const form = createEmptyForm()
    form.ownerType = 'company'
    form.legalForm = 'sci'
    form.taxpayerSubcategory = 'sci_location'
    expect(detailsLostOnCategoryChange(form, 'succession')).toEqual(['legalForm'])
    applyCategoryChange(form, 'succession')
    expect(form.legalForm).toBe('')
    expect(form.taxpayerSubcategory).toBe('')
    form.deceasedName = 'Kouassi Bernard'
    expect(detailsLostOnCategoryChange(form, 'nonprofit')).toEqual(['deceased'])
    applyCategoryChange(form, 'nonprofit')
    expect(form.deceasedName).toBe('')
  })

  it('does not ask when switching between the two person categories', () => {
    const form = createEmptyForm()
    form.firstName = 'Aya'
    expect(detailsLostOnCategoryChange(form, 'individual_enterprise')).toEqual([])
  })

  it('removes the kind when the legal form changes', () => {
    const form = createEmptyForm()
    form.ownerType = 'company'
    form.legalForm = 'sci'
    form.taxpayerSubcategory = 'sci_location'
    applyLegalFormChange(form, 'sarl')
    expect(form.legalForm).toBe('sarl')
    expect(form.taxpayerSubcategory).toBe('')
    expect(buildCreateRequest({ ...form, companyName: 'X', managerName: 'Y', email: 'a@b.co' }).taxpayerSubcategory).toBe('')
  })
})

describe('what is sent', () => {
  it('sends the company fields only for an organisation', () => {
    const form = createEmptyForm()
    form.ownerType = 'company'
    form.companyName = 'SCI Les Palmiers'
    form.managerName = 'Aya Koné'
    form.legalForm = 'sci'
    form.taxpayerSubcategory = 'sci_location'
    form.firstName = 'stale'
    const req = buildCreateRequest(form)
    expect(req).toMatchObject({ companyName: 'SCI Les Palmiers', legalForm: 'sci', taxpayerSubcategory: 'sci_location', firstName: '' })
  })

  it('never carries a legal form for an estate and sends no invitation by default', () => {
    const form = createEmptyForm()
    form.ownerType = 'succession'
    form.legalForm = 'sci'
    expect(buildCreateRequest(form).legalForm).toBe('')
    expect(buildCreateRequest(form).sendInvitation).toBe(false)
  })

  it('builds the succession body from the filled fields only, or nothing', () => {
    const form = createEmptyForm()
    form.ownerType = 'succession'
    expect(buildSuccessionBody(form)).toBeNull()
    form.deceasedName = 'Kouassi Bernard'
    form.deathDate = '2026-01-31'
    form.heirCount = '4'
    expect(buildSuccessionBody(form)).toEqual({ deceased_name: 'Kouassi Bernard', death_date: '2026-01-31', heir_count: 4 })
    form.ownerType = 'company'
    expect(buildSuccessionBody(form)).toBeNull()
  })
})

describe('naming', () => {
  it('names the owner and its representative on documents', () => {
    const form = createEmptyForm()
    form.ownerType = 'company'
    form.companyName = 'SCI Les Palmiers'
    form.managerSalutation = 'mrs'
    form.managerName = 'Aya Koné'
    expect(documentOwnerName(form, t)).toBe('SCI Les Palmiers, represented by Ms Aya Koné')
  })

  it('computes initials and masks numbers', () => {
    expect(initialsOf('Ms Aya Koné')).toBe('MA')
    expect(initialsOf('')).toBe('?')
    expect(maskTaxNumber('1234567A')).toBe('••••567A')
    expect(maskTaxNumber('')).toBe('')
  })
})

describe('draft storage', () => {
  beforeEach(() => vi.stubGlobal('localStorage', memoryStorage()))

  it('scopes the key to the agency and the user', () => {
    expect(draftStorageKey('t1', 'u1')).not.toBe(draftStorageKey('t1', 'u2'))
    expect(draftStorageKey('t1', 'u1')).not.toBe(draftStorageKey('t2', 'u1'))
  })

  it('round-trips the form and step, without sensitive numbers or an invitation', () => {
    const key = draftStorageKey('t1', 'u1')
    const form = createEmptyForm()
    form.firstName = 'Aya'
    form.email = 'aya@example.test'
    form.taxId = '1234567A'
    form.nationalId = 'CI123'
    form.sendInvitation = true
    form.bankAccounts.push({ method: 'bank', bankName: 'B', accountHolderName: 'H', accountNumber: '999', label: '', currency: '', isPrimary: true })
    expect(writeDraft(key, form, 1)).toBe(true)
    const stored = readDraft(key)!
    expect(stored.step).toBe(1)
    expect(JSON.stringify(stored)).not.toContain('CI123')
    expect(JSON.stringify(stored)).not.toContain('999')
    const restored = formFromDraft(stored)
    expect(restored.firstName).toBe('Aya')
    expect(restored.taxId).toBe('1234567A')
    expect(restored.nationalId).toBe('')
    expect(restored.sendInvitation).toBe(false)
    expect(restored.bankAccounts).toEqual([])
    clearDraft(key)
    expect(readDraft(key)).toBeNull()
  })

  it('ignores a corrupt draft', () => {
    localStorage.setItem('k', '{not json')
    expect(readDraft('k')).toBeNull()
  })
})

describe('capacity and the postal address', () => {
  it('sends the representative capacity only for an organisation with a representative', () => {
    const form = createEmptyForm()
    form.ownerType = 'company'
    form.companyName = 'SCI Les Palmiers'
    form.managerName = 'Aya Koné'
    form.managerCapacity = 'gerant'
    expect(buildCreateRequest(form).managerCapacity).toBe('gerant')
    form.managerName = ''
    expect(buildCreateRequest(form).managerCapacity).toBe('')
    form.ownerType = 'individual'
    form.managerName = 'Contact'
    expect(buildCreateRequest(form).managerCapacity).toBe('')
  })

  it('forgets the capacity when the category leaves organisations', () => {
    const form = createEmptyForm()
    form.ownerType = 'company'
    form.managerCapacity = 'gerant'
    applyCategoryChange(form, 'individual')
    expect(form.managerCapacity).toBe('')
  })

  it('sends no postal address when it is provided later', () => {
    const form = createEmptyForm()
    form.postalAddress = { fields: { kind: 'po_box', line1: '01 BP 1', locality: 'Abidjan' }, line: '01 BP 1 Abidjan' }
    expect(buildCreateRequest(form).postalAddress).not.toBeNull()
    form.postalDeferred = true
    expect(buildCreateRequest(form).postalAddress).toBeNull()
  })
})

describe('display name', () => {
  it('is sent for organisations and estates, and dropped when the owner becomes a person', () => {
    const form = { ...createEmptyForm(), ownerType: 'joint_tenancy', companyName: 'AYANTS DROIT Serifou', displayName: '  Serifou  ' }
    expect(buildCreateRequest(form).displayName).toBe('Serifou')
    expect(buildCreateRequest({ ...form, ownerType: 'individual', firstName: 'Aya', lastName: 'Koné' }).displayName).toBe('')
    applyCategoryChange(form, 'individual')
    expect(form.displayName).toBe('')
  })
})
