import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, type VueWrapper } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { ownerErrorTarget, toCreateOwnerPayload } from '../features/owners/payload'
import { EMPTY_OWNER } from '../features/owners/schemas'
import { invitationOutcome, type ApiOwner } from '../features/owners/types'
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

/** Submit and wait until the form is no longer submitting. */
async function submit(wrapper: VueWrapper) {
  await wrapper.get('[data-testid="owner-form"]').trigger('submit')
  await vi.waitFor(() => {
    const button = wrapper.find('[data-testid="owner-form-submit"]')
    if (button.exists() && button.attributes('disabled') !== undefined)
      throw new Error('submitting')
  })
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
    // The Owners menu entry stays highlighted on the form.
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

  it('asks for the names and email of an individual before sending anything', async () => {
    const calls = signedIn()
    const { wrapper } = await mountAt('/en/agency/owners/new')

    await submit(wrapper)

    const text = wrapper.text()
    expect(text).toContain('Enter the first name.')
    expect(text).toContain('Enter the last name.')
    expect(text).toContain('Enter an email address.')
    expect(postCalls(calls)).toHaveLength(0)
  })

  it("offers the categories of the agency's country", async () => {
    signedIn({ 'GET /settings/ui-schemas/owner_category': ok(CI_OWNER_CATEGORIES) })
    const { wrapper } = await mountAt('/en/agency/owners/new')
    await settle()

    for (const type of ['individual', 'individual_enterprise', 'succession', 'joint_tenancy'])
      expect(wrapper.find(`[data-testid="owner-type-${type}"]`).exists()).toBe(true)
    // Côte d'Ivoire has neither: the backend refuses them (invalid_party_category).
    expect(wrapper.find('[data-testid="owner-type-trust"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="owner-type-partnership"]').exists()).toBe(false)
  })

  it('asks an estate (succession) for its name and representative', async () => {
    const calls = signedIn({ 'GET /settings/ui-schemas/owner_category': ok(CI_OWNER_CATEGORIES) })
    const { wrapper } = await mountAt('/en/agency/owners/new')
    await settle()

    await chooseType(wrapper, 'succession')
    expect(wrapper.text()).toContain('Name of the estate')
    expect(wrapper.find('input[name="first_name"]').exists()).toBe(false)
    await type(wrapper, 'email', 'heirs.dosso@example.com')
    await submit(wrapper)

    expect(wrapper.text()).toContain('Enter the name.')
    expect(wrapper.text()).toContain("Enter the representative's name.")
    expect(postCalls(calls)).toHaveLength(0)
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
    // The phone field has no country picked here, so a short local number needs one.
    expect(wrapper.text()).toContain('Choose a country, or start the number with +.')
  })

  it('creates a company and confirms it on the list', async () => {
    const calls = signedIn({ 'POST /owners': ok(CREATED) })
    const { wrapper } = await mountAt('/en/agency/owners/new')

    await chooseType(wrapper, 'company')
    await type(wrapper, 'company_name', '  Baobab Immobilier ')
    await type(wrapper, 'manager_name', 'Yao Kouadio')
    await type(wrapper, 'email', 'contact@baobab.example')
    await type(wrapper, 'phone', '+225 07 00 00 00 00')
    await type(wrapper, 'city', 'Abidjan')
    await submit(wrapper)

    expect(lastCall(postCalls(calls))?.body).toEqual({
      owner_type: 'company',
      status: 'active',
      email: 'contact@baobab.example',
      company_name: 'Baobab Immobilier',
      manager_name: 'Yao Kouadio',
      // Stored in the international form the shared phone field sends.
      phone: '+2250700000000',
      address: { street: '', city: 'Abidjan', postal_code: '', country: '' },
      send_invitation: false,
    })
    expect(router.currentRoute.value.name).toBe('agency.owners')
    expect(wrapper.get('[data-testid="owner-notice"]').text()).toContain(
      'Baobab Immobilier was added with ID P-00042.',
    )
    // The list is fetched again so the new owner shows up.
    expect(calls.filter((c) => c.route === 'GET /owners').length).toBeGreaterThan(0)
  })

  it('reads the invitation outcome of a new owner, never its error text', () => {
    expect(invitationOutcome({ ...CREATED, invitation_status: 'pending' })).toBe('sent')
    expect(
      invitationOutcome({ ...CREATED, invitation_status: 'failed', invitation_error: 'smtp: 550' }),
    ).toBe('failed')
    expect(invitationOutcome({ ...CREATED, invitation_status: 'none' })).toBeNull()
    expect(invitationOutcome(CREATED)).toBeNull()
  })

  it('says on the list when the portal invitation could not be sent, with a way to resend', async () => {
    signedIn({
      'POST /owners': ok({
        ...CREATED,
        invitation_status: 'failed',
        invitation_error: 'dial tcp 10.0.0.5:587: connection refused',
      }),
    })
    const { wrapper } = await mountAt('/en/agency/owners/new')
    await chooseType(wrapper, 'company')
    await type(wrapper, 'company_name', 'Baobab Immobilier')
    await type(wrapper, 'manager_name', 'Yao Kouadio')
    await type(wrapper, 'email', 'contact@baobab.example')
    await submit(wrapper)

    expect(router.currentRoute.value.name).toBe('agency.owners')
    const notice = wrapper.get('[data-testid="owner-notice"]').text()
    expect(notice).toContain('Baobab Immobilier was added with ID P-00042.')
    expect(notice).toContain('The portal invitation could not be sent.')
    // The backend's own reason stays out of the page.
    expect(notice).not.toContain('connection refused')
    await wrapper.get('[data-testid="owner-notice"] button[data-button]').trigger('click')
    await vi.waitFor(() =>
      expect(router.currentRoute.value.fullPath).toBe(`/en/agency/owners/${CREATED.id}`),
    )
  })

  it('confirms a sent invitation', async () => {
    signedIn({ 'POST /owners': ok({ ...CREATED, invitation_status: 'pending' }) })
    const { wrapper } = await mountAt('/en/agency/owners/new')
    await chooseType(wrapper, 'company')
    await type(wrapper, 'company_name', 'Baobab Immobilier')
    await type(wrapper, 'manager_name', 'Yao Kouadio')
    await type(wrapper, 'email', 'contact@baobab.example')
    await submit(wrapper)
    expect(wrapper.get('[data-testid="owner-notice"]').text()).toContain(
      'The portal invitation was sent.',
    )
  })

  it('shows a duplicate on the email field', async () => {
    signedIn({
      'POST /owners': fail(500, 'internal_error', 'owner with this email and name already exists'),
    })
    const { wrapper } = await mountAt('/en/agency/owners/new')

    await type(wrapper, 'first_name', 'Awa')
    await type(wrapper, 'last_name', 'Koné')
    await type(wrapper, 'email', 'awa@example.com')
    await submit(wrapper)

    expect(wrapper.text()).toContain('An owner with this email and name already exists.')
    expect(router.currentRoute.value.name).toBe('agency.owners.new')
  })

  it('explains a reached plan limit', async () => {
    signedIn({ 'POST /owners': fail(409, 'entitlement.quota_exceeded') })
    const { wrapper } = await mountAt('/en/agency/owners/new')

    await type(wrapper, 'first_name', 'Awa')
    await type(wrapper, 'last_name', 'Koné')
    await type(wrapper, 'email', 'awa@example.com')
    await submit(wrapper)

    expect(wrapper.get('[data-testid="owner-form-error"]').text()).toContain(
      "Your plan's owner limit is reached.",
    )
  })

  it('asks before leaving with unsaved changes', async () => {
    signedIn()
    const { wrapper } = await mountAt('/en/agency/owners/new')

    await type(wrapper, 'first_name', 'Awa')
    await router.push({ name: 'agency.owners', params: { locale: 'en' } }).catch(() => {})
    await flushPromises()

    expect(router.currentRoute.value.name).toBe('agency.owners.new')
    const dialog = () => document.querySelector('[data-testid="confirm-leave"]')
    expect(dialog()?.textContent).toContain('Leave without saving?')

    document.querySelector<HTMLElement>('[data-testid="confirm-leave-stay"]')!.click()
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('agency.owners.new')
    expect(wrapper.get<HTMLInputElement>('input[name="first_name"]').element.value).toBe('Awa')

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
    await submit(wrapper)
    expect(wrapper.text()).toContain('Saisissez le prénom.')
  })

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
