import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, type VueWrapper } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import {
  hasLegacyAddressOnly,
  ownerToWizardValues,
  successionUpdate,
  toOwnerUpdate,
} from '../features/owners/create/edit'
import { ownerWizardSchema } from '../features/owners/create/schema'
import { ownerErrorTarget } from '../features/owners/payload'
import type { ApiOwner, ApiOwnerDetail, OwnerSuccessionCase } from '../features/owners/types'
import { applyBrand } from '../lib/brand'
import {
  authResponse,
  fail,
  lastCall,
  mockApi,
  mountAt,
  ok,
  router,
  setBrowserLanguages,
} from './helpers'

beforeEach(() => {
  localStorage.clear()
  setBrowserLanguages(['en-US'])
})

afterEach(() => {
  applyBrand(null)
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

// Invented people and organisations (docs/DEVELOPMENT_GUIDE.md §16).
const COMPANY: ApiOwnerDetail = {
  id: 'owner-1',
  created_at: '2026-01-10T09:00:00Z',
  owner_type: 'company',
  first_name: '',
  last_name: '',
  company_name: 'Baobab Immobilier',
  manager_name: 'Yao Kouadio',
  email: 'contact@baobab.example',
  phone: '+2250700000000',
  secondary_phone: '',
  owner_code: 'P-00042',
  status: 'active',
  verification_status: 'verified',
  id_verification_status: 'verified',
  properties_count: 3,
  legal_form: 'sarl',
  postal_address: {
    fields: { kind: 'po_box', line1: '01 BP 4521', locality: 'Abidjan 01' },
    line: '01 BP 4521, Abidjan 01',
  },
  address: { street: 'Rue des Jardins', city: 'Abidjan', postal_code: '', country: 'CI' },
  tax_id: '1234567A',
  version: 3,
  invitation_status: 'none',
  has_linked_user: false,
  has_identity_docs: true,
}

/** The company's legal representative, kept with its representatives. */
const MANAGER = {
  id: 'rep-1',
  role: 'legal_representative',
  full_name: 'Yao Kouadio',
  capacity: 'gerant',
  is_primary: true,
  verification_status: 'verified',
}

const ESTATE: ApiOwnerDetail = {
  ...COMPANY,
  owner_type: 'succession',
  company_name: 'Estate of the late Rajesh Nair',
  manager_name: 'Kavya Nair',
  legal_form: '',
  tax_id: '',
}
const ESTATE_CASE: OwnerSuccessionCase = {
  id: 'case-1',
  owner_id: 'owner-1',
  deceased_salutation: 'mr',
  deceased_name: 'Rajesh Nair',
  death_date: '2026-11-02T00:00:00Z',
  reported_on: '2026-12-30T00:00:00Z',
  status: 'pending',
  heir_count: 2,
}

/** The Côte d'Ivoire lists the form reads (GET /settings/ui-schemas/{name}). */
const CI_SCHEMAS = {
  'GET /settings/ui-schemas/business_registration': ok({
    name: 'business_registration',
    fields: [{ key: 'legal_form', options: [{ value: 'sarl' }, { value: 'sci' }] }],
  }),
  'GET /settings/ui-schemas/representative_capacity': ok({
    name: 'representative_capacity',
    fields: [{ key: 'capacity', options: [{ value: 'gerant' }, { value: 'directeur_general' }] }],
  }),
  'GET /settings/ui-schemas/postal_address': ok({
    name: 'postal_address',
    parties: ['owner', 'renter_organization'],
    fields: [
      { key: 'kind', required: true, options: [{ value: 'po_box' }, { value: 'street' }] },
      { key: 'line1', required: true },
      { key: 'line2' },
      { key: 'locality', required: true },
      { key: 'region' },
      { key: 'postal_code' },
    ],
  }),
  'GET /settings/ui-schemas/party_tax_identity': ok({
    name: 'party_tax_identity',
    fields: [{ key: 'tax_number', validation: { pattern: '^[0-9]{7} ?[A-Z]$' } }],
  }),
}

const page = (items: ApiOwner[]) =>
  ok({
    items,
    total: items.length,
    page: 1,
    page_size: 20,
    total_pages: 1,
    has_next: false,
    has_previous: false,
  })

type Handlers = Parameters<typeof mockApi>[0]

/** A returning agency user with the given permissions; one owner to edit. */
function signedIn(extra: Handlers = {}, permissions = ['*:*']) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored-refresh')
  const role = {
    name: 'Agency Administrator',
    slug: 'agency_admin',
    ui_profile: 'agency_dashboard',
    permissions: permissions.map((slug) => ({ slug })),
  }
  return mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard', { primary_role: role })),
    'GET /owners': page([COMPANY]),
    'GET /owners/owner-1': ok(COMPANY),
    'GET /owners/owner-1/representatives': ok({ representatives: [MANAGER] }),
    ...CI_SCHEMAS,
    ...extra,
  })
}

const putCalls = (calls: ReturnType<typeof mockApi>) =>
  calls.filter((c) => c.route === 'PUT /owners/owner-1')

/** vee-validate validates on a short timer: let it run, then let the DOM catch up. */
async function settle() {
  await new Promise((resolve) => setTimeout(resolve, 20))
  await flushPromises()
}

async function type(wrapper: VueWrapper, name: string, value: string) {
  const input = wrapper.get(`input[name="${name}"]`)
  await input.setValue(value)
  await input.trigger('blur')
  await settle()
}

async function submit(wrapper: VueWrapper) {
  await wrapper.get('[data-testid="owner-form"]').trigger('submit')
  await vi.waitFor(() => {
    const button = wrapper.find('[data-testid="owner-form-submit"]')
    if (button.exists() && button.attributes('disabled') !== undefined) throw new Error('saving')
  })
  await settle()
}

const inputValue = (wrapper: VueWrapper, name: string) =>
  wrapper.get<HTMLInputElement>(`input[name="${name}"]`).element.value

const EDIT_INPUTS = { capacityAvailable: true, asksPostalAddress: true }
const parse = (values: object) => ownerWizardSchema().parse(values)

describe('owner edit payload', () => {
  it('starts from the owner, its capacity and postal address, and sends nothing unchanged', () => {
    const initial = ownerToWizardValues(COMPANY, { capacity: 'gerant', succession: null })
    expect(initial).toMatchObject({
      owner_type: 'company',
      company_name: 'Baobab Immobilier',
      legal_form: 'sarl',
      manager_name: 'Yao Kouadio',
      manager_capacity: 'gerant',
      address_kind: 'po_box',
      address_line1: '01 BP 4521',
      address_locality: 'Abidjan 01',
      tax_id: '',
      status: 'active',
    })
    expect(toOwnerUpdate({ form: parse(initial), initial, owner: COMPANY, ...EDIT_INPUTS })).toEqual({})
  })

  it('sends only the changed fields, a typed tax number and a status the API applies', () => {
    const initial = ownerToWizardValues(COMPANY, { capacity: 'gerant', succession: null })
    const form = parse({
      ...initial,
      display_name: 'Baobab',
      manager_capacity: 'directeur_general',
      address_line1: '01 BP 9000',
      phone: '',
      tax_id: '7654321b',
      status: 'inactive',
    })
    expect(toOwnerUpdate({ form, initial, owner: COMPANY, ...EDIT_INPUTS })).toEqual({
      display_name: 'Baobab',
      manager_capacity: 'directeur_general',
      phone: '',
      postal_address: {
        fields: { kind: 'po_box', line1: '01 BP 9000', locality: 'Abidjan 01' },
      },
      status: 'inactive',
      tax_id: '7654321B',
    })
    // No capacity list in the country: the capacity is never sent.
    expect(
      toOwnerUpdate({ form, initial, owner: COMPANY, capacityAvailable: false, asksPostalAddress: true }),
    ).not.toHaveProperty('manager_capacity')
  })

  it('sends the new kind and its names when the type changes, and drops the legal form', () => {
    const initial = ownerToWizardValues(COMPANY, { capacity: 'gerant', succession: null })
    const form = parse({
      ...initial,
      owner_type: 'individual',
      first_name: 'Awa',
      last_name: 'Koné',
      company_name: '',
      legal_form: '',
      manager_name: '',
    })
    expect(toOwnerUpdate({ form, initial, owner: COMPANY, ...EDIT_INPUTS })).toMatchObject({
      owner_type: 'individual',
      first_name: 'Awa',
      last_name: 'Koné',
      salutation: '',
      manager_name: '',
      legal_form: '',
    })
  })

  it('shows an old flat address as the postal address and saves it in that form', () => {
    const legacy = { ...COMPANY, postal_address: null }
    expect(hasLegacyAddressOnly(legacy)).toBe(true)
    const initial = ownerToWizardValues(legacy, { capacity: '', succession: null })
    expect(initial).toMatchObject({ address_kind: 'street', address_line1: 'Rue des Jardins', address_locality: 'Abidjan' })
    expect(
      toOwnerUpdate({ form: parse(initial), initial, owner: legacy, ...EDIT_INPUTS }).postal_address,
    ).toEqual({ fields: { kind: 'street', line1: 'Rue des Jardins', locality: 'Abidjan' } })
  })

  it("saves only the estate's deceased details that changed, and clears an emptied one", () => {
    const initial = ownerToWizardValues(ESTATE, { capacity: '', succession: ESTATE_CASE })
    expect(initial).toMatchObject({ deceased_name: 'Rajesh Nair', death_date: '2026-11-02', heir_count: '2' })
    expect(successionUpdate(parse(initial), initial)).toBeNull()
    expect(successionUpdate(parse({ ...initial, heir_count: '3' }), initial)).toEqual({ heir_count: 3 })
    expect(successionUpdate(parse({ ...initial, death_date: '', heir_count: '' }), initial)).toEqual({
      death_date: '',
      heir_count: 0,
    })
  })

  it('sends no postal address for an owner without one when the address was left empty', () => {
    const bare = { ...COMPANY, postal_address: null, address: undefined }
    const initial = ownerToWizardValues(bare, { capacity: '', succession: null })
    expect(initial.address_kind).toBe('po_box')
    const body = toOwnerUpdate({ form: parse(initial), initial, owner: bare, ...EDIT_INPUTS })
    expect(body).toEqual({})
  })

  it('keeps the stored parts the form does not show when the address changes', () => {
    const withCountry = {
      ...COMPANY,
      postal_address: { fields: { kind: 'po_box', line1: '01 BP 4521', locality: 'Abidjan 01', country: 'CI' } },
    }
    const initial = ownerToWizardValues(withCountry, { capacity: '', succession: null })
    const form = parse({ ...initial, address_line1: '01 BP 9000' })
    expect(toOwnerUpdate({ form, initial, owner: withCountry, ...EDIT_INPUTS }).postal_address).toEqual({
      fields: { country: 'CI', kind: 'po_box', line1: '01 BP 9000', locality: 'Abidjan 01' },
    })
  })

  it('asks for every postal part the country requires once an address is given', () => {
    const rules = () => ({ postalRequired: ['kind', 'line1', 'locality'] })
    const initial = ownerToWizardValues(COMPANY, { capacity: '', succession: null })
    const issues = (values: object) =>
      (ownerWizardSchema(rules).safeParse(values).error?.issues ?? []).map((i) => [i.path[0], i.message])

    expect(issues({ ...initial, address_locality: '' })).toEqual([
      ['address_locality', 'owners.validation.addressPartRequired'],
    ])
    expect(issues({ ...initial, address_line1: '', address_locality: '' })).toEqual([])
    expect(issues({ ...initial, address_locality: '', postal_later: true })).toEqual([])
  })

  it("points the server's country rule errors at their fields", () => {
    expect(ownerErrorTarget(400, 'invalid_postal_address', null)).toEqual({
      field: 'address_line1',
      key: 'owners.validation.postalAddressInvalid',
    })
    expect(ownerErrorTarget(400, 'invalid_legal_form', null)).toEqual({
      field: 'legal_form',
      key: 'owners.validation.legalFormInvalid',
    })
  })
})

describe('edit owner page', () => {
  it('opens from the pencil in the owners table', async () => {
    signedIn()
    const { wrapper } = await mountAt('/en/agency/owners')

    const link = wrapper.get('[data-testid="edit-owner"]')
    expect(link.attributes('aria-label')).toBe('Edit Baobab Immobilier')
    await link.trigger('click')
    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('agency.owners.edit'), {
      timeout: 5000, // first visit compiles the lazy page
    })
    await vi.waitFor(() => expect(wrapper.find('[data-testid="owner-form"]').exists()).toBe(true))

    expect(router.currentRoute.value.params.id).toBe('owner-1')
    expect(wrapper.get('[aria-current="page"]').text()).toContain('Owners')
  })

  it('hides the pencil and refuses the page without owners:write', async () => {
    signedIn({}, ['owners:read'])
    const { wrapper } = await mountAt('/en/agency/owners')
    expect(wrapper.find('[data-testid="edit-owner"]').exists()).toBe(false)

    await router.push('/en/agency/owners/owner-1/edit')
    await flushPromises()
    expect(wrapper.find('[data-testid="owner-form"]').exists()).toBe(false)
  })

  it('fills the form with the new fields and leaves out what the API cannot change', async () => {
    signedIn()
    const { wrapper } = await mountAt('/en/agency/owners/owner-1/edit')

    expect(wrapper.text()).toContain('Edit owner')
    expect(wrapper.text()).toContain('P-00042')
    expect(inputValue(wrapper, 'company_name')).toBe('Baobab Immobilier')
    expect(inputValue(wrapper, 'manager_name')).toBe('Yao Kouadio')
    expect(inputValue(wrapper, 'email')).toBe('contact@baobab.example')
    expect(inputValue(wrapper, 'address_line1')).toBe('01 BP 4521')
    expect(inputValue(wrapper, 'address_locality')).toBe('Abidjan 01')

    expect(wrapper.get('[data-testid="owner-type-company"]').attributes('data-state')).toBe('checked')
    expect(wrapper.find('[data-testid="owner-type-individual"]').exists()).toBe(true)
    // Identity numbers cannot be changed here; the tax number shows its last four.
    expect(wrapper.find('[data-testid="owner-identification"]').exists()).toBe(false)
    expect(wrapper.text()).toContain('The current number ends in 567A.')
    expect(inputValue(wrapper, 'tax_id')).toBe('')
    expect(wrapper.find('input[name="postal_later"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="owner-onboarding-checklist"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="owner-status-active"]').attributes('data-state')).toBe('checked')
  })

  it('saves only what changed and opens the owner', async () => {
    const updated = { ...COMPANY, company_name: 'Baobab Immobilier SARL', status: 'inactive' }
    const calls = signedIn({ 'PUT /owners/owner-1': ok(updated) })
    const { wrapper } = await mountAt('/en/agency/owners/owner-1/edit')

    await type(wrapper, 'company_name', 'Baobab Immobilier SARL')
    await type(wrapper, 'phone', '')
    await type(wrapper, 'address_line1', '01 BP 9000')
    await wrapper.get('[data-testid="owner-status-inactive"]').trigger('click')
    await settle()
    await submit(wrapper)

    expect(lastCall(putCalls(calls))?.body).toEqual({
      company_name: 'Baobab Immobilier SARL',
      phone: '',
      postal_address: { fields: { kind: 'po_box', line1: '01 BP 9000', locality: 'Abidjan 01' } },
      status: 'inactive',
    })
    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('agency.owners.detail'))
    expect(document.body.textContent).toContain("Baobab Immobilier SARL's details are saved.")
  })

  it("asks for the town before saving an old address that has none", async () => {
    const noTown = {
      ...COMPANY,
      postal_address: null,
      address: { street: 'Rue des Jardins', city: '', postal_code: '', country: 'CI' },
    }
    const calls = signedIn({ 'GET /owners/owner-1': ok(noTown), 'PUT /owners/owner-1': ok(noTown) })
    const { wrapper } = await mountAt('/en/agency/owners/owner-1/edit')

    await type(wrapper, 'email', 'office@baobab.example')
    await submit(wrapper)

    expect(putCalls(calls)).toHaveLength(0)
    expect(wrapper.text()).toContain('Enter this to complete the postal address.')
  })

  it("keeps a phone from a country the list does not have, with its country code, when edited", async () => {
    const indian = { ...COMPANY, phone: '+919820041873' }
    const calls = signedIn({ 'GET /owners/owner-1': ok(indian), 'PUT /owners/owner-1': ok(indian) })
    const { wrapper } = await mountAt('/en/agency/owners/owner-1/edit')

    const number = wrapper.get<HTMLInputElement>('input[name="phone"]')
    expect(number.element.value).toBe('+91 98200 41873')
    await number.setValue('+91 98200 41874')
    await number.trigger('blur')
    await settle()
    await submit(wrapper)

    expect(lastCall(putCalls(calls))?.body).toEqual({ phone: '+919820041874' })
  })

  it('goes back to the owner without a request when nothing changed', async () => {
    const calls = signedIn()
    const { wrapper } = await mountAt('/en/agency/owners/owner-1/edit')

    await submit(wrapper)

    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('agency.owners.detail'))
    expect(putCalls(calls)).toHaveLength(0)
    expect(document.querySelector('[data-testid="confirm-leave"]')).toBeNull()
  })

  it('checks the same rules as a new owner', async () => {
    const calls = signedIn()
    const { wrapper } = await mountAt('/en/agency/owners/owner-1/edit')

    await type(wrapper, 'company_name', '')
    await type(wrapper, 'email', 'not-an-email')
    await type(wrapper, 'tax_id', '12AB')
    await submit(wrapper)

    expect(wrapper.text()).toContain('Enter the name.')
    expect(wrapper.text()).toContain('Enter a valid email address.')
    expect(wrapper.text()).toContain("This tax number does not match your country's format.")
    expect(putCalls(calls)).toHaveLength(0)
  })

  it('warns before a type change drops what was entered', async () => {
    signedIn()
    const { wrapper } = await mountAt('/en/agency/owners/owner-1/edit')

    await wrapper.get('[data-testid="owner-type-individual"]').trigger('click')
    await settle()

    expect(document.body.textContent).toContain('Change owner type?')
    expect(document.body.textContent).toContain('the company or organisation name')
    expect(inputValue(wrapper, 'company_name')).toBe('Baobab Immobilier')
  })

  it("saves an estate's deceased on its case", async () => {
    const calls = signedIn({
      'GET /owners/owner-1': ok(ESTATE),
      'GET /owners/owner-1/succession': ok({ case: ESTATE_CASE, payout_held: true }),
      'PUT /owners/owner-1/succession': ok({ case: { ...ESTATE_CASE, heir_count: 3 }, payout_held: true }),
    })
    const { wrapper } = await mountAt('/en/agency/owners/owner-1/edit')

    expect(inputValue(wrapper, 'deceased_name')).toBe('Rajesh Nair')
    await type(wrapper, 'heir_count', '3')
    await submit(wrapper)

    expect(putCalls(calls)).toHaveLength(0)
    // Only the detail that changed: the others are kept by the server.
    expect(lastCall(calls.filter((c) => c.route === 'PUT /owners/owner-1/succession'))?.body).toEqual({
      heir_count: 3,
    })
    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('agency.owners.detail'))
  })

  it('shows a duplicate on the email field', async () => {
    signedIn({
      'PUT /owners/owner-1': fail(
        500,
        'internal_error',
        'validation failed: another owner with this email and name already exists',
      ),
    })
    const { wrapper } = await mountAt('/en/agency/owners/owner-1/edit')

    await type(wrapper, 'email', 'awa@example.com')
    await submit(wrapper)

    expect(wrapper.text()).toContain('An owner with this email and name already exists.')
    expect(router.currentRoute.value.name).toBe('agency.owners.edit')
  })

  it('asks before leaving with unsaved changes', async () => {
    signedIn()
    const { wrapper } = await mountAt('/en/agency/owners/owner-1/edit')

    await type(wrapper, 'address_locality', 'Bouaké')
    await router.push({ name: 'agency.owners', params: { locale: 'en' } }).catch(() => {})
    await flushPromises()

    expect(router.currentRoute.value.name).toBe('agency.owners.edit')
    expect(document.querySelector('[data-testid="confirm-leave"]')?.textContent).toContain(
      'Leave without saving?',
    )
  })

  it('says when the owner does not exist', async () => {
    signedIn({ 'GET /owners/owner-1': fail(404, 'not_found') })
    const { wrapper } = await mountAt('/en/agency/owners/owner-1/edit')

    expect(wrapper.get('[data-testid="owner-load-error"]').text()).toContain(
      'This owner no longer exists.',
    )
    expect(wrapper.find('[data-testid="owner-form"]').exists()).toBe(false)
  })

  it('offers a retry when loading fails', async () => {
    let fails = true
    signedIn({
      'GET /owners/owner-1': () => (fails ? fail(500, 'internal_error') : ok(COMPANY)),
    })
    const { wrapper } = await mountAt('/en/agency/owners/owner-1/edit')

    expect(wrapper.text()).toContain('The owner could not be loaded.')
    fails = false
    await wrapper.get('[data-testid="owner-load-error"] button').trigger('click')
    await vi.waitFor(() => expect(wrapper.find('[data-testid="owner-form"]').exists()).toBe(true))
  })

  it('speaks French', async () => {
    signedIn()
    const { wrapper } = await mountAt('/fr/agency/owners/owner-1/edit')

    expect(wrapper.text()).toContain('Modifier le propriétaire')
    expect(wrapper.text()).toContain('Mettez à jour les informations de Baobab Immobilier.')
    expect(wrapper.text()).toContain('Enregistrer')
  })
})
