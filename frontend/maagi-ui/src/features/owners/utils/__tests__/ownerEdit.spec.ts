import { describe, expect, it } from 'vitest'
import type { Owner } from '@/stores/owner'
import { buildOwnerUpdate, legacyAddressToPostal, ownerToEditForm, type OwnerEditContext, type OwnerEditForm } from '../ownerEdit'

const ctx: OwnerEditContext = { capacity: 'gerant', taxpayerSubcategory: 'sci_location', agencyCountry: 'CI', formatLine: (f) => [f.line1, f.locality].filter(Boolean).join('\n') }

const owner = (over: Partial<Owner> = {}): Owner => ({
  id: 'o1',
  email: 'a@example.com',
  firstName: '',
  lastName: '',
  companyName: 'SCI Amedee',
  managerName: 'Paule Balanga',
  userType: 'owner',
  status: 'active',
  ownerType: 'company',
  legalForm: 'sci',
  createdAt: '',
  updatedAt: '',
  postalAddress: { fields: { kind: 'po_box', line1: '04 BP 2344', locality: 'Abidjan' }, line: '04 BP 2344\nAbidjan' },
  taxInfo: { taxManagementPreference: 'agency', defaultCommissionType: 'percentage', defaultCommissionValue: 8 },
  ...over,
})

const inputs = (form: OwnerEditForm, original: Owner, extra: Partial<Parameters<typeof buildOwnerUpdate>[0]> = {}) => ({
  form,
  original,
  ctx,
  capacityAvailable: true,
  asksPostalAddress: true,
  formatPostal: ctx.formatLine!,
  removeTaxNumber: false,
  taxNumber: '',
  originalSubcategory: 'sci_location',
  ...extra,
})

describe('ownerToEditForm', () => {
  it('loads the tax preference, the commission, the capacity, the kind and the postal address', () => {
    const form = ownerToEditForm(owner(), ctx)
    expect(form.taxManagementPreference).toBe('agency')
    expect(form.defaultCommissionType).toBe('percentage')
    expect(form.defaultCommissionValue).toBe(8)
    expect(form.managerCapacity).toBe('gerant')
    expect(form.taxpayerSubcategory).toBe('sci_location')
    expect(form.legalForm).toBe('sci')
    expect(form.postalAddress?.fields.locality).toBe('Abidjan')
    // Documents and the tax number stay blank: blank keeps the stored value.
    expect(form.taxId).toBe('')
    expect(form.nationalId).toBe('')
  })

  it('shows a legacy flat address as the postal address when there is no postal address', () => {
    const form = ownerToEditForm(owner({ postalAddress: null, address: { street: '12 rue des Jardins', city: 'Cocody' } }), ctx)
    expect(form.postalAddress?.fields).toEqual({ kind: 'street', line1: '12 rue des Jardins', locality: 'Cocody' })
  })
})

describe('legacyAddressToPostal', () => {
  it('keeps the country, region and postal code only abroad', () => {
    const abroad = legacyAddressToPostal({ street: '1 rue X', city: 'Lyon', postalCode: '69001', region: 'ARA', country: 'fr' }, ctx)
    expect(abroad?.fields).toEqual({ kind: 'street', line1: '1 rue X', locality: 'Lyon', country: 'FR', region: 'ARA', postal_code: '69001' })
    const home = legacyAddressToPostal({ street: '1 rue X', city: 'Abidjan', postalCode: '01', country: 'CI' }, ctx)
    expect(home?.fields).toEqual({ kind: 'street', line1: '1 rue X', locality: 'Abidjan' })
  })

  it('is null when nothing usable is stored', () => {
    expect(legacyAddressToPostal(undefined, ctx)).toBeNull()
    expect(legacyAddressToPostal({ region: 'X' }, ctx)).toBeNull()
  })
})

describe('buildOwnerUpdate', () => {
  it('sends nothing when nothing changed', () => {
    const o = owner()
    expect(buildOwnerUpdate(inputs(ownerToEditForm(o, ctx), o))).toEqual({})
  })

  it('sends the changed capacity and locality only', () => {
    const o = owner()
    const form = ownerToEditForm(o, ctx)
    form.managerCapacity = 'president'
    form.postalAddress = { fields: { ...form.postalAddress!.fields, locality: 'Bouake' }, line: '' }
    const req = buildOwnerUpdate(inputs(form, o))
    expect(req.managerCapacity).toBe('president')
    expect(req.postalAddress?.fields.locality).toBe('Bouake')
    expect(Object.keys(req).sort()).toEqual(['managerCapacity', 'postalAddress'])
  })

  it('saves a legacy address as the postal address and never sends the legacy block', () => {
    const o = owner({ postalAddress: null, address: { street: '12 rue des Jardins', city: 'Cocody' } })
    const req = buildOwnerUpdate(inputs(ownerToEditForm(o, ctx), o))
    expect(req.postalAddress?.fields.line1).toBe('12 rue des Jardins')
    expect(req.address).toBeUndefined()
  })

  it('sends the tax preference and the commission field by field', () => {
    const o = owner()
    const form = ownerToEditForm(o, ctx)
    form.taxManagementPreference = 'exempt'
    expect(buildOwnerUpdate(inputs(form, o)).taxInfo).toEqual({ taxManagementPreference: 'exempt' })
    form.defaultCommissionType = 'fixed'
    form.defaultCommissionValue = 5000
    expect(buildOwnerUpdate(inputs(form, o)).taxInfo).toEqual({ taxManagementPreference: 'exempt', defaultCommissionType: 'fixed', defaultCommissionValue: 5000 })
  })

  it('sends a typed identity document and the tax number, "" when it is removed', () => {
    const o = owner()
    const form = ownerToEditForm(o, ctx)
    form.nationalId = ' CI0012 '
    expect(buildOwnerUpdate(inputs(form, o, { taxNumber: '1234567A' }))).toMatchObject({ nationalId: 'CI0012', taxId: '1234567A' })
    expect(buildOwnerUpdate(inputs(form, o, { removeTaxNumber: true })).taxId).toBe('')
  })

  it('names the type change and what the new type needs', () => {
    const o = owner({ ownerType: 'individual', firstName: 'A', lastName: 'B', companyName: '', managerName: '', legalForm: '', taxInfo: undefined, postalAddress: null })
    const form = ownerToEditForm(o, { ...ctx, capacity: '', taxpayerSubcategory: '' })
    form.ownerType = 'company'
    form.companyName = 'Acme'
    form.managerName = 'A B'
    const req = buildOwnerUpdate(inputs(form, o, { originalSubcategory: '', ctx: { ...ctx, capacity: '' } }))
    expect(req).toMatchObject({ ownerType: 'company', companyName: 'Acme', managerName: 'A B' })
  })
})

describe('display name', () => {
  it('is loaded into the form and saved only when it changed, never for a person', () => {
    const original = owner({ displayName: 'Résidence Amédée' })
    const form = ownerToEditForm(original, ctx)
    expect(form.displayName).toBe('Résidence Amédée')
    expect(buildOwnerUpdate(inputs(form, original)).displayName).toBeUndefined()
    expect(buildOwnerUpdate(inputs({ ...form, displayName: 'Amédée' }, original)).displayName).toBe('Amédée')
    expect(buildOwnerUpdate(inputs({ ...form, displayName: '' }, original)).displayName).toBe('') // '' clears it
    const person = owner({ ownerType: 'individual', firstName: 'Aya', lastName: 'Koné', companyName: '' })
    expect(buildOwnerUpdate(inputs({ ...ownerToEditForm(person, ctx), displayName: 'X' }, person)).displayName).toBeUndefined()
  })
})

describe('legacy address on the owner page and the edit page', () => {
  const read = (street: string) => (street === '22 BP 1765 Abidjan' ? { kind: 'po_box', line1: '22 BP 1765', locality: 'Abidjan' } : null)
  const withParse = { ...ctx, parseStreet: read }

  it('prefills a one-line post office box the pack can read as a PO box', () => {
    const p = legacyAddressToPostal({ street: '22 BP 1765 Abidjan', city: '', country: 'Côte d’Ivoire' }, withParse)
    expect(p?.fields).toEqual({ kind: 'po_box', line1: '22 BP 1765', locality: 'Abidjan' })
  })

  it('otherwise prefills a street with the city as locality; a country written out does not make it foreign', () => {
    const p = legacyAddressToPostal({ street: '12 rue des Palmiers', city: 'Cocody', country: 'Côte d’Ivoire' }, withParse)
    expect(p?.fields).toEqual({ kind: 'street', line1: '12 rue des Palmiers', locality: 'Cocody' })
  })

  it('an address with neither street nor city is no address', () => {
    expect(legacyAddressToPostal({ country: 'Côte d’Ivoire' }, withParse)).toBeNull()
    expect(legacyAddressToPostal(null, withParse)).toBeNull()
  })
})
