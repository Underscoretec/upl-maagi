import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, type VueWrapper } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { ownerErrorTarget, toCreateOwnerPayload } from '../features/owners/payload'
import { EMPTY_OWNER } from '../features/owners/schemas'
import { invitationOutcome, type ApiOwner } from '../features/owners/types'
import { EMPTY_WIZARD } from '../features/owners/create/schema'
import {
  clearedOnTypeChange,
  detailsLostOnTypeChange,
  toSuccessionPayload,
  toWizardOwnerPayload,
} from '../features/owners/create/wizard'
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
const CREATED: ApiOwner = {
  id: 'owner-9',
  created_at: '2026-12-01T09:00:00Z',
  owner_type: 'company',
  first_name: '',
  last_name: '',
  company_name: 'Baobab Immobilier',
  email: 'contact@baobab.example',
  phone: '',
  status: 'active',
  owner_code: 'P-00042',
  verification_status: 'pending',
  id_verification_status: 'pending',
  properties_count: 0,
}

const emptyPage = ok({
  items: [],
  total: 0,
  page: 1,
  page_size: 20,
  total_pages: 0,
  has_next: false,
  has_previous: false,
})

type Handlers = Parameters<typeof mockApi>[0]

/** GET /settings/ui-schemas/owner_category for Côte d'Ivoire: no trust, no partnership. */
const CI_OWNER_CATEGORIES = {
  name: 'owner_category',
  empty: false,
  fields: [
    {
      key: 'category',
      options: [
        'individual',
        'individual_enterprise',
        'company',
        'nonprofit',
        'public_body',
        'other_organization',
        'succession',
        'joint_tenancy',
      ].map((value) => ({ value })),
    },
  ],
}

/** A returning agency user with the given permissions; GET /owners is an empty page. */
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
    'GET /owners': emptyPage,
    ...extra,
  })
}

const postCalls = (calls: ReturnType<typeof mockApi>) =>
  calls.filter((c) => c.route === 'POST /owners')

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

async function chooseType(wrapper: VueWrapper, ownerType: string) {
  await wrapper.get(`[data-testid="owner-type-${ownerType}"]`).trigger('click')
  await settle()
}

describe('owner payload', () => {
  it('sends only the names for the type, active status, and no empty fields', () => {
    expect(
      toCreateOwnerPayload({
        ...EMPTY_OWNER,
        owner_type: 'individual',
        first_name: 'Awa',
        last_name: 'Koné',
        company_name: 'left over',
        email: 'awa@example.com',
      }),
    ).toEqual({
      owner_type: 'individual',
      status: 'active',
      email: 'awa@example.com',
      first_name: 'Awa',
      last_name: 'Koné',
      send_invitation: false,
    })

    const company = toCreateOwnerPayload({
      ...EMPTY_OWNER,
      owner_type: 'company',
      first_name: 'left over',
      company_name: 'Baobab Immobilier',
      email: 'contact@baobab.example',
      city: 'Abidjan',
    })
    expect(company).toMatchObject({ company_name: 'Baobab Immobilier', status: 'active' })
    expect(company).not.toHaveProperty('first_name')
    expect(company.address).toEqual({ street: '', city: 'Abidjan', postal_code: '', country: '' })
  })

  it('puts known backend errors on their field and the rest on the form', () => {
    expect(
      ownerErrorTarget(500, 'internal_error', 'owner with this email and name already exists'),
    ).toEqual({ field: 'email', key: 'owners.form.errors.duplicate' })
    expect(
      ownerErrorTarget(
        500,
        'internal_error',
        'manager name (primary contact) is required for joint tenancy',
      ),
    ).toEqual({ field: 'manager_name', key: 'owners.validation.representativeRequired' })
    expect(ownerErrorTarget(409, 'entitlement.quota_exceeded', undefined)).toEqual({
      key: 'owners.form.errors.quota',
    })
    expect(ownerErrorTarget(403, 'forbidden', undefined)).toEqual({
      key: 'owners.form.errors.forbidden',
    })
    expect(
      ownerErrorTarget(
        500,
        'internal_error',
        'failed to encrypt passport number: encryption failed: encryption key not found: version 1',
      ),
    ).toEqual({ key: 'owners.form.errors.encryption' })
    expect(ownerErrorTarget(500, 'internal_error', 'boom')).toEqual({
      key: 'owners.form.errors.generic',
    })
  })
})

/** The Côte d'Ivoire lists the wizard reads (GET /settings/ui-schemas/{name}). */
const CI_SCHEMAS: Handlers = {
  'GET /settings/ui-schemas/owner_category': ok(CI_OWNER_CATEGORIES),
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
    fields: [{ key: 'kind', options: [{ value: 'po_box' }, { value: 'street' }] }],
  }),
  'GET /settings/ui-schemas/party_tax_identity': ok({
    name: 'party_tax_identity',
    fields: [{ key: 'tax_number', validation: { pattern: '^[0-9]{7} ?[A-Z]$' } }],
  }),
}

/** Continue (or create, on the last step) and let validation and requests finish. */
async function next(wrapper: VueWrapper) {
  await wrapper.get('[data-testid="owner-form"]').trigger('submit')
  await settle()
}

const stepOf = (wrapper: VueWrapper) =>
  wrapper.get('[data-testid="owner-wizard-step"]').attributes('data-step')

/** Pick a type under "More types". */
async function chooseMoreType(wrapper: VueWrapper, ownerType: string) {
  await wrapper.get('[data-testid="owner-type-more"]').trigger('keydown', { key: 'Enter' })
  await flushPromises()
  document.querySelector<HTMLElement>(`[data-testid="owner-type-${ownerType}"]`)!.click()
  await settle()
}

/** Choose an option of a select field by its label. */
async function pick(wrapper: VueWrapper, name: string, label: string) {
  // The test DOM has no scrolling, which the select asks for when it opens.
  Element.prototype.scrollIntoView = () => {}
  await wrapper.get(`[data-testid="field-${name}"]`).trigger('keydown', { key: 'Enter' })
  await flushPromises()
  const option = [...document.querySelectorAll<HTMLElement>('[role="option"]')].find(
    (el) => el.textContent?.trim() === label,
  )!
  option.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
  await settle()
}

const bodyText = () => document.body.textContent ?? ''

describe('owner wizard payloads', () => {
  it('sends a company with its legal form, representative and postal address', () => {
    expect(
      toWizardOwnerPayload({
        ...EMPTY_WIZARD,
        owner_type: 'company',
        first_name: 'left over',
        company_name: 'Mehta & Sons Realty',
        display_name: 'Mehta Realty',
        legal_form: 'sarl',
        manager_salutation: 'mr',
        manager_name: 'Rohan Mehta',
        manager_capacity: 'gerant',
        email: 'accounts@mehta-sons.example.com',
        address_kind: 'po_box',
        address_line1: '01 BP 1234',
        address_locality: 'Abidjan 01',
        tax_id: '1234567a',
      }),
    ).toEqual({
      owner_type: 'company',
      status: 'active',
      email: 'accounts@mehta-sons.example.com',
      company_name: 'Mehta & Sons Realty',
      display_name: 'Mehta Realty',
      legal_form: 'sarl',
      manager_name: 'Rohan Mehta',
      manager_salutation: 'mr',
      manager_capacity: 'gerant',
      postal_address: { fields: { kind: 'po_box', line1: '01 BP 1234', locality: 'Abidjan 01' } },
      tax_id: '1234567A',
      send_invitation: false,
    })
  })

  it('leaves the address out when it is provided later, and names a person without company fields', () => {
    const body = toWizardOwnerPayload({
      ...EMPTY_WIZARD,
      owner_type: 'individual',
      salutation: 'mrs',
      first_name: 'Ananya',
      last_name: 'Iyer',
      company_name: 'left over',
      legal_form: 'sarl',
      email: 'ananya.iyer@example.com',
      address_line1: '01 BP 99',
      postal_later: true,
    })
    expect(body).toMatchObject({ first_name: 'Ananya', last_name: 'Iyer', salutation: 'mrs' })
    expect(body).not.toHaveProperty('company_name')
    expect(body).not.toHaveProperty('legal_form')
    expect(body).not.toHaveProperty('postal_address')
  })

  it("sends an estate's deceased details only when given", () => {
    const estate = { ...EMPTY_WIZARD, owner_type: 'succession' }
    expect(toSuccessionPayload(estate)).toBeNull()
    expect(
      toSuccessionPayload({ ...estate, deceased_salutation: 'mr', deceased_name: 'Suresh Nair', death_date: '2026-03-14', heir_count: '3' }),
    ).toEqual({ deceased_salutation: 'mr', deceased_name: 'Suresh Nair', death_date: '2026-03-14', heir_count: 3 })
    expect(toSuccessionPayload({ ...EMPTY_WIZARD, deceased_name: 'Suresh Nair' })).toBeNull()
  })

  it('says what a type change drops, and keeps the contact details', () => {
    const person = { ...EMPTY_WIZARD, first_name: 'Ananya', national_id: 'CI0012345', email: 'a@example.com' }
    expect(detailsLostOnTypeChange(person, 'company')).toEqual(['person', 'identification'])
    expect(detailsLostOnTypeChange(person, 'individual_enterprise')).toEqual([])
    expect(clearedOnTypeChange('individual', 'company')).not.toHaveProperty('email')
  })
})

describe('new owner page', () => {
  it('opens from the Add owner menu', async () => {
    signedIn()
    const { wrapper } = await mountAt('/en/agency/owners')

    await wrapper.get('[data-testid="add-owner"]').trigger('keydown', { key: 'Enter' })
    await flushPromises()
    const link = document.querySelector<HTMLAnchorElement>('[data-testid="new-owner"]')
    expect(link?.textContent).toContain('New owner')
    link!.click()
    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('agency.owners.new'), {
      timeout: 5000, // first visit compiles the lazy page
    })
    await flushPromises()

    expect(wrapper.find('[data-testid="owner-form"]').exists()).toBe(true)
    expect(wrapper.get('[aria-current="page"]').text()).toContain('Owners')
  })

  it('hides New owner and refuses the page without owners:create', async () => {
    signedIn({}, ['owners:read'])
    const { wrapper } = await mountAt('/en/agency/owners')

    await wrapper.get('[data-testid="add-owner"]').trigger('keydown', { key: 'Enter' })
    await flushPromises()
    expect(document.querySelector('[data-testid="new-owner"]')).toBeNull()

    await router.push('/en/agency/owners/new')
    await flushPromises()
    expect(wrapper.find('[data-testid="owner-form"]').exists()).toBe(false)
  })

  it('asks for the names and email of an individual before going on', async () => {
    const calls = signedIn()
    const { wrapper } = await mountAt('/en/agency/owners/new')

    await next(wrapper)

    const text = wrapper.text()
    expect(text).toContain('Enter the first name.')
    expect(text).toContain('Enter the last name.')
    expect(text).toContain('Enter an email address.')
    expect(stepOf(wrapper)).toBe('details')
    expect(postCalls(calls)).toHaveLength(0)
  })

  it("shows the usual types as cards and the country's other types under More types", async () => {
    signedIn(CI_SCHEMAS)
    const { wrapper } = await mountAt('/en/agency/owners/new')
    await settle()

    for (const type of ['individual', 'individual_enterprise', 'company'])
      expect(wrapper.find(`[data-testid="owner-type-${type}"]`).exists()).toBe(true)
    await wrapper.get('[data-testid="owner-type-more"]').trigger('keydown', { key: 'Enter' })
    await flushPromises()
    for (const type of ['nonprofit', 'succession', 'joint_tenancy'])
      expect(document.querySelector(`[data-testid="owner-type-${type}"]`)).not.toBeNull()
    // Côte d'Ivoire has neither: the backend refuses them (invalid_party_category).
    expect(document.querySelector('[data-testid="owner-type-trust"]')).toBeNull()
    expect(document.querySelector('[data-testid="owner-type-partnership"]')).toBeNull()
  })

  it('asks an estate for its label and representative', async () => {
    const calls = signedIn(CI_SCHEMAS)
    const { wrapper } = await mountAt('/en/agency/owners/new')
    await settle()

    await chooseMoreType(wrapper, 'succession')
    expect(wrapper.text()).toContain('Estate label')
    expect(wrapper.find('input[name="first_name"]').exists()).toBe(false)
    await type(wrapper, 'email', 'meera.nair@example.com')
    await next(wrapper)

    expect(wrapper.text()).toContain('Enter the name.')
    expect(wrapper.text()).toContain("Enter the representative's name.")
    expect(postCalls(calls)).toHaveLength(0)
  })

  it("fills an estate's label from the deceased's name", async () => {
    signedIn(CI_SCHEMAS)
    const { wrapper } = await mountAt('/en/agency/owners/new')
    await settle()
    await chooseMoreType(wrapper, 'succession')

    await type(wrapper, 'deceased_name', 'Suresh Nair')
    await wrapper.get('[data-testid="owner-estate-fill"]').trigger('click')
    await settle()

    expect(wrapper.get<HTMLInputElement>('input[name="company_name"]').element.value).toBe(
      'Estate of the late Suresh Nair',
    )
    expect(wrapper.get('[data-testid="owner-document-preview"]').text()).toBe('Estate of the late Suresh Nair')
  })

  it('names a sole proprietor like a person', async () => {
    signedIn()
    const { wrapper } = await mountAt('/en/agency/owners/new')

    await chooseType(wrapper, 'individual_enterprise')
    expect(wrapper.find('input[name="first_name"]').exists()).toBe(true)
    expect(wrapper.find('input[name="company_name"]').exists()).toBe(false)
  })

  it('rejects a malformed email and phone number', async () => {
    signedIn()
    const { wrapper } = await mountAt('/en/agency/owners/new')

    await type(wrapper, 'email', 'not-an-email')
    await type(wrapper, 'phone', '12')

    expect(wrapper.text()).toContain('Enter a valid email address.')
    expect(wrapper.text()).toContain('Choose a country, or start the number with +.')
  })

  it('warns before a type change drops typed details', async () => {
    signedIn()
    const { wrapper } = await mountAt('/en/agency/owners/new')

    await type(wrapper, 'first_name', 'Ananya')
    await chooseType(wrapper, 'company')
    expect(bodyText()).toContain("Changing the type removes what was entered for: the person's title and names.")
    expect(wrapper.find('input[name="company_name"]').exists()).toBe(false)

    document.querySelector<HTMLElement>('[data-testid="confirm-action-confirm"]')?.click()
    await settle()
    expect(wrapper.find('input[name="company_name"]').exists()).toBe(true)
  })

  it('reminds that another owner uses the email, without stopping', async () => {
    signedIn({
      'GET /owners': (_body, _init, query) =>
        ok({
          items: query?.search
            ? [{ ...CREATED, id: 'owner-3', company_name: 'Baobab Immobilier', email: 'contact@baobab.example' }]
            : [],
          total: query?.search ? 1 : 0,
          page: 1,
          page_size: 20,
          total_pages: 1,
          has_next: false,
          has_previous: false,
        }),
    })
    const { wrapper } = await mountAt('/en/agency/owners/new')

    await type(wrapper, 'email', 'Contact@Baobab.example')
    await vi.waitFor(() => expect(wrapper.find('[data-testid="owner-duplicate-email"]').exists()).toBe(true), { timeout: 2000 })
    const notice = wrapper.get('[data-testid="owner-duplicate-email"]')
    expect(notice.text()).toContain('Open Baobab Immobilier')
    expect(notice.get('a').attributes('href')).toBe('/en/agency/owners/owner-3')
    expect(notice.text()).toContain('You can continue.')
  })

  it('creates a company through the three steps, with its payout account, and opens it', async () => {
    const calls = signedIn({
      ...CI_SCHEMAS,
      'POST /owners': ok(CREATED),
      'POST /owners/owner-9/bank-accounts': ok({ id: 'acct-1' }),
    })
    const { wrapper } = await mountAt('/en/agency/owners/new')
    await settle()

    await chooseType(wrapper, 'company')
    await type(wrapper, 'company_name', '  Baobab Immobilier ')
    await pick(wrapper, 'legal_form', 'SARL')
    await type(wrapper, 'manager_name', 'Yao Kouadio')
    await pick(wrapper, 'manager_capacity', 'Gerant')
    await type(wrapper, 'email', 'contact@baobab.example')
    await type(wrapper, 'phone', '+225 07 00 00 00 00')
    await type(wrapper, 'address_line1', '01 BP 1234')
    await type(wrapper, 'address_locality', 'Abidjan 01')
    expect(wrapper.get('[data-testid="owner-document-preview"]').text()).toBe(
      'Baobab Immobilier, represented by Yao Kouadio',
    )
    await next(wrapper)
    expect(stepOf(wrapper)).toBe('documents')

    await type(wrapper, 'tax_id', '12345')
    await next(wrapper)
    expect(wrapper.text()).toContain('tax number') // the country's format is checked
    expect(stepOf(wrapper)).toBe('documents')
    await type(wrapper, 'tax_id', '1234567a')
    await next(wrapper)
    expect(stepOf(wrapper)).toBe('review')
    expect(wrapper.get('[data-testid="owner-review-tax-number"]').text()).toBe('•••• 567a')
    expect(wrapper.get('[data-testid="owner-review-postal-address"]').text()).toContain('01 BP 1234')

    // A payout account, through the owner page's own form.
    await wrapper.get('[data-testid="owner-review-add-account"]').trigger('click')
    await flushPromises()
    const dialog = () => document.querySelector<HTMLElement>('[role="dialog"]')!
    const fill = async (name: string, value: string) => {
      const input = dialog().querySelector<HTMLInputElement>(`input[name="${name}"]`)!
      input.value = value
      input.dispatchEvent(new Event('input'))
      input.dispatchEvent(new Event('blur'))
      await settle()
    }
    await fill('account_holder_name', 'Baobab Immobilier SARL')
    await fill('bank_name', 'Société Générale CI')
    await fill('account_number', 'CI93 CI008 01234567890123 45')
    dialog().querySelector<HTMLFormElement>('form')!.dispatchEvent(new Event('submit', { cancelable: true }))
    await settle()
    expect(wrapper.get('[data-testid="owner-review-account-0"]').text()).toContain('Société Générale CI')
    expect(calls.filter((c) => c.route === 'POST /owners/owner-9/bank-accounts')).toHaveLength(0)

    await next(wrapper)

    expect(lastCall(postCalls(calls))?.body).toEqual({
      owner_type: 'company',
      status: 'active',
      email: 'contact@baobab.example',
      company_name: 'Baobab Immobilier',
      legal_form: 'sarl',
      manager_name: 'Yao Kouadio',
      manager_capacity: 'gerant',
      phone: '+2250700000000',
      postal_address: { fields: { kind: 'po_box', line1: '01 BP 1234', locality: 'Abidjan 01' } },
      tax_id: '1234567A',
      send_invitation: false,
    })
    expect(lastCall(calls.filter((c) => c.route === 'POST /owners/owner-9/bank-accounts'))?.body).toMatchObject({
      account_holder_name: 'Baobab Immobilier SARL',
      bank_name: 'Société Générale CI',
      account_number: 'CI93 CI008 01234567890123 45',
    })
    await vi.waitFor(() => expect(router.currentRoute.value.fullPath).toBe('/en/agency/owners/owner-9'))
    expect(bodyText()).toContain('Baobab Immobilier was added with ID P-00042.')
  })

  it("opens an estate's succession case after creating it, and warns when that fails", async () => {
    const calls = signedIn({
      ...CI_SCHEMAS,
      'POST /owners': ok({ ...CREATED, owner_type: 'succession', company_name: 'Estate of the late Suresh Nair' }),
      'PUT /owners/owner-9/succession': fail(500, 'internal_error'),
    })
    const { wrapper } = await mountAt('/en/agency/owners/new')
    await settle()

    await chooseMoreType(wrapper, 'succession')
    await type(wrapper, 'company_name', 'Estate of the late Suresh Nair')
    await type(wrapper, 'manager_name', 'Meera Nair')
    await type(wrapper, 'deceased_name', 'Suresh Nair')
    await type(wrapper, 'heir_count', '3')
    await type(wrapper, 'email', 'meera.nair@example.com')
    await wrapper.get('[data-testid="owner-postal-later"]').trigger('click')
    await settle()
    await next(wrapper)
    await next(wrapper)
    expect(wrapper.find('[data-testid="owner-review-estate-hold"]').exists()).toBe(true)
    await next(wrapper)

    expect(lastCall(postCalls(calls))?.body).toMatchObject({
      owner_type: 'succession',
      company_name: 'Estate of the late Suresh Nair',
      manager_name: 'Meera Nair',
    })
    expect(lastCall(postCalls(calls))?.body).not.toHaveProperty('postal_address')
    expect(lastCall(calls.filter((c) => c.route === 'PUT /owners/owner-9/succession'))?.body).toEqual({
      deceased_name: 'Suresh Nair',
      heir_count: 3,
    })
    await vi.waitFor(() => expect(router.currentRoute.value.fullPath).toBe('/en/agency/owners/owner-9'))
    expect(bodyText()).toContain('the deceased details could not be saved')
  })

  it('reads the invitation outcome of a new owner, never its error text', () => {
    expect(invitationOutcome({ ...CREATED, invitation_status: 'pending' })).toBe('sent')
    expect(
      invitationOutcome({ ...CREATED, invitation_status: 'failed', invitation_error: 'smtp: 550' }),
    ).toBe('failed')
    expect(invitationOutcome({ ...CREATED, invitation_status: 'none' })).toBeNull()
    expect(invitationOutcome(CREATED)).toBeNull()
  })

  it('says when the portal invitation could not be sent, never with the backend reason', async () => {
    const calls = signedIn({
      'POST /owners': ok({
        ...CREATED,
        invitation_status: 'failed',
        invitation_error: 'dial tcp 10.0.0.5:587: connection refused',
      }),
    })
    const { wrapper } = await mountAt('/en/agency/owners/new')
    await type(wrapper, 'first_name', 'Ananya')
    await type(wrapper, 'last_name', 'Iyer')
    await type(wrapper, 'email', 'ananya.iyer@example.com')
    await next(wrapper)
    await next(wrapper)
    await wrapper.get('[data-testid="owner-invite-toggle"]').trigger('click')
    await settle()
    expect(wrapper.get('[data-testid="owner-form-submit"]').text()).toBe('Create & invite owner')
    await next(wrapper)

    expect(lastCall(postCalls(calls))?.body).toMatchObject({ send_invitation: true })
    await vi.waitFor(() => expect(router.currentRoute.value.fullPath).toBe('/en/agency/owners/owner-9'))
    expect(bodyText()).toContain('The portal invitation could not be sent.')
    expect(bodyText()).not.toContain('connection refused')
  })

  it('takes a duplicate back to the email field', async () => {
    signedIn({
      'POST /owners': fail(500, 'internal_error', 'owner with this email and name already exists'),
    })
    const { wrapper } = await mountAt('/en/agency/owners/new')

    await type(wrapper, 'first_name', 'Ananya')
    await type(wrapper, 'last_name', 'Iyer')
    await type(wrapper, 'email', 'ananya.iyer@example.com')
    await next(wrapper)
    await next(wrapper)
    await next(wrapper)

    expect(stepOf(wrapper)).toBe('details')
    expect(wrapper.text()).toContain('An owner with this email and name already exists.')
    expect(router.currentRoute.value.name).toBe('agency.owners.new')
  })

  it('explains a reached plan limit', async () => {
    signedIn({ 'POST /owners': fail(409, 'entitlement.quota_exceeded') })
    const { wrapper } = await mountAt('/en/agency/owners/new')

    await type(wrapper, 'first_name', 'Ananya')
    await type(wrapper, 'last_name', 'Iyer')
    await type(wrapper, 'email', 'ananya.iyer@example.com')
    await next(wrapper)
    await next(wrapper)
    await next(wrapper)

    expect(wrapper.get('[data-testid="owner-form-error"]').text()).toContain(
      "Your plan's owner limit is reached.",
    )
  })

  it('saves a draft on this device without identity numbers, and resumes it', async () => {
    signedIn()
    const first = await mountAt('/en/agency/owners/new')
    await type(first.wrapper, 'first_name', 'Ananya')
    await type(first.wrapper, 'last_name', 'Iyer')
    await type(first.wrapper, 'email', 'ananya.iyer@example.com')
    await next(first.wrapper)
    await type(first.wrapper, 'national_id', 'CI0012345678')
    await first.wrapper.get('[data-testid="owner-save-draft"]').trigger('click')
    await settle()
    expect(bodyText()).toContain('Draft saved on this device.')

    const stored = Object.entries(localStorage).find(([key]) => key.startsWith('maagi:owner-create-draft:'))
    expect(stored).toBeDefined()
    expect(stored![1]).toContain('Ananya')
    expect(stored![1]).not.toContain('CI0012345678')

    // Leave (the unsaved form still asks), then come back.
    const { wrapper } = first
    await router.push({ name: 'agency.owners', params: { locale: 'en' } }).catch(() => {})
    await flushPromises()
    document.querySelector<HTMLElement>('[data-testid="confirm-leave-leave"]')!.click()
    await flushPromises()
    await router.push('/en/agency/owners/new')
    await vi.waitFor(
      () => expect(wrapper.find('[data-testid="owner-draft-banner"]').exists()).toBe(true),
      { timeout: 5000 },
    )
    await wrapper.get('[data-testid="owner-draft-resume"]').trigger('click')
    await settle()
    expect(stepOf(wrapper)).toBe('documents')
    expect(wrapper.get<HTMLInputElement>('input[name="national_id"]').element.value).toBe('')
    await wrapper.get('[data-testid="owner-wizard-back"]').trigger('click')
    await settle()
    expect(wrapper.get<HTMLInputElement>('input[name="first_name"]').element.value).toBe('Ananya')
  })

  it('asks before leaving with unsaved changes', async () => {
    signedIn()
    const { wrapper } = await mountAt('/en/agency/owners/new')

    await type(wrapper, 'first_name', 'Ananya')
    await router.push({ name: 'agency.owners', params: { locale: 'en' } }).catch(() => {})
    await flushPromises()

    expect(router.currentRoute.value.name).toBe('agency.owners.new')
    const dialog = () => document.querySelector('[data-testid="confirm-leave"]')
    expect(dialog()?.textContent).toContain('Leave without saving?')

    document.querySelector<HTMLElement>('[data-testid="confirm-leave-stay"]')!.click()
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('agency.owners.new')
    expect(wrapper.get<HTMLInputElement>('input[name="first_name"]').element.value).toBe('Ananya')

    await router.push({ name: 'agency.owners', params: { locale: 'en' } }).catch(() => {})
    await flushPromises()
    document.querySelector<HTMLElement>('[data-testid="confirm-leave-leave"]')!.click()
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('agency.owners')
  })

  it('leaves an untouched form without asking', async () => {
    signedIn()
    const { wrapper } = await mountAt('/en/agency/owners/new')

    await router.push({ name: 'agency.owners', params: { locale: 'en' } })
    await flushPromises()

    expect(router.currentRoute.value.name).toBe('agency.owners')
    expect(document.querySelector('[data-testid="confirm-leave"]')).toBeNull()
    expect(wrapper.find('[data-testid="owner-form"]').exists()).toBe(false)
  })

  it('speaks French', async () => {
    signedIn()
    const { wrapper } = await mountAt('/fr/agency/owners/new')

    expect(wrapper.text()).toContain('Nouveau propriétaire')
    expect(wrapper.text()).toContain('Particulier')
    expect(wrapper.text()).toContain('Détails du propriétaire')
    await next(wrapper)
    expect(wrapper.text()).toContain('Saisissez le prénom.')
  })
})

describe('owner errors', () => {
  it('puts a 400 rule code on its field, whatever the case, and never uses the backend text', () => {
    expect(ownerErrorTarget(400, 'INVALID_PHONE', 'bad phone')).toEqual({
      field: 'phone',
      key: 'owners.validation.phoneInvalid',
    })
    expect(ownerErrorTarget(400, 'invalid_email', undefined)).toEqual({
      field: 'email',
      key: 'owners.validation.emailInvalid',
    })
    expect(ownerErrorTarget(400, 'EMAIL_REQUIRED', undefined)).toEqual({
      field: 'email',
      key: 'owners.validation.emailRequired',
    })
    expect(ownerErrorTarget(400, 'MANAGER_NAME_REQUIRED', undefined)).toEqual({
      field: 'manager_name',
      key: 'owners.validation.representativeRequired',
    })
    expect(ownerErrorTarget(400, 'NAME_REQUIRED', undefined)).toEqual({
      key: 'owners.form.errors.nameRequired',
    })
    expect(ownerErrorTarget(400, 'INVALID_OWNER_TYPE', undefined)).toEqual({
      key: 'owners.form.errors.invalidType',
    })
    // The country rules (owner and renter onboarding redesign).
    expect(ownerErrorTarget(400, 'invalid_party_category', 'not offered')).toEqual({
      field: 'owner_type',
      key: 'owners.form.errors.invalidType',
    })
    expect(ownerErrorTarget(400, 'invalid_tax_number', 'bad format')).toEqual({
      field: 'tax_id',
      key: 'owners.validation.taxIdInvalid',
    })
    expect(ownerErrorTarget(400, 'owner.validation_failed', 'missing')).toEqual({
      key: 'owners.form.errors.missingDetails',
    })
    // The same code on another status is not a field rule.
    expect(ownerErrorTarget(500, 'INVALID_PHONE', undefined)).toEqual({
      key: 'owners.form.errors.generic',
    })
  })
})
