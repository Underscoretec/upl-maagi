import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, type VueWrapper } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { ownerToFormValues, toUpdateOwnerPayload } from '../features/owners/payload'
import { ownerFormSchema } from '../features/owners/schemas'
import type { ApiOwner } from '../features/owners/types'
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
const COMPANY: ApiOwner = {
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
  address: { street: 'Rue des Jardins', city: 'Abidjan', postal_code: '', country: 'CI' },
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

describe('owner edit payload', () => {
  it('starts from the owner and round-trips without changes', () => {
    const values = ownerFormSchema.parse(ownerToFormValues(COMPANY))
    expect(values).toMatchObject({
      owner_type: 'company',
      status: 'active',
      company_name: 'Baobab Immobilier',
      city: 'Abidjan',
    })
    expect(toUpdateOwnerPayload(values, COMPANY)).toEqual({
      company_name: 'Baobab Immobilier',
      manager_name: 'Yao Kouadio',
      email: 'contact@baobab.example',
      phone: '+2250700000000',
      secondary_phone: '',
      address: { street: 'Rue des Jardins', city: 'Abidjan', postal_code: '', country: 'CI' },
    })
  })

  it('keeps an address that has only a postal code and a country (backend 4.3)', () => {
    const partial = {
      ...COMPANY,
      address: { street: '', city: '', postal_code: '01 BP 1234', country: 'CI' },
    }
    const values = ownerFormSchema.parse(ownerToFormValues(partial))
    expect(values).toMatchObject({ postal_code: '01 BP 1234', country: 'CI' })
    // Saving without touching the address sends it back whole: nothing is erased.
    expect(toUpdateOwnerPayload(values, partial)).toMatchObject({
      address: { street: '', city: '', postal_code: '01 BP 1234', country: 'CI' },
    })
  })

  it('clears an emptied address and sends a status only when it changes to one the API applies', () => {
    const values = ownerFormSchema.parse({
      ...ownerToFormValues(COMPANY),
      street: '',
      city: '',
      country: '',
      status: 'inactive',
    })
    expect(toUpdateOwnerPayload(values, COMPANY)).toMatchObject({
      address: { street: '', city: '', postal_code: '', country: '' },
      status: 'inactive',
    })

    const pending = { ...COMPANY, status: 'pending', address: null }
    const unchanged = ownerFormSchema.parse(ownerToFormValues(pending))
    const payload = toUpdateOwnerPayload(unchanged, pending)
    expect(payload).not.toHaveProperty('status')
    expect(payload).not.toHaveProperty('address')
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

  it('fills the form, locks the type and leaves out what the API cannot change', async () => {
    signedIn()
    const { wrapper } = await mountAt('/en/agency/owners/owner-1/edit')

    expect(wrapper.text()).toContain('Edit owner')
    expect(wrapper.text()).toContain('P-00042')
    expect(inputValue(wrapper, 'company_name')).toBe('Baobab Immobilier')
    expect(inputValue(wrapper, 'manager_name')).toBe('Yao Kouadio')
    expect(inputValue(wrapper, 'email')).toBe('contact@baobab.example')
    expect(inputValue(wrapper, 'city')).toBe('Abidjan')

    expect(wrapper.get('[data-testid="owner-type"]').text()).toContain('Company')
    expect(wrapper.text()).toContain('The owner type cannot be changed')
    expect(wrapper.find('[data-testid="owner-type-individual"]').exists()).toBe(false)
    expect(wrapper.find('input[name="national_id"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="send-invitation"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="owner-status-active"]').attributes('data-state')).toBe(
      'checked',
    )
  })

  it('saves the changes and confirms on the list', async () => {
    const updated = { ...COMPANY, company_name: 'Baobab Immobilier SARL', status: 'inactive' }
    const calls = signedIn({ 'PUT /owners/owner-1': ok(updated) })
    const { wrapper } = await mountAt('/en/agency/owners/owner-1/edit')

    await type(wrapper, 'company_name', 'Baobab Immobilier SARL')
    await type(wrapper, 'phone', '')
    await wrapper.get('[data-testid="owner-status-inactive"]').trigger('click')
    await settle()
    await submit(wrapper)

    expect(lastCall(putCalls(calls))?.body).toEqual({
      company_name: 'Baobab Immobilier SARL',
      manager_name: 'Yao Kouadio',
      email: 'contact@baobab.example',
      phone: '',
      secondary_phone: '',
      address: { street: 'Rue des Jardins', city: 'Abidjan', postal_code: '', country: 'CI' },
      status: 'inactive',
    })
    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('agency.owners'))
    await flushPromises()
    expect(wrapper.get('[data-testid="owner-notice"]').text()).toContain(
      'Baobab Immobilier SARL was updated.',
    )
  })

  it('goes back without a request when nothing changed', async () => {
    const calls = signedIn()
    const { wrapper } = await mountAt('/en/agency/owners/owner-1/edit')

    await submit(wrapper)

    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('agency.owners'))
    expect(putCalls(calls)).toHaveLength(0)
    expect(document.querySelector('[data-testid="confirm-leave"]')).toBeNull()
  })

  it('checks the same rules as a new owner', async () => {
    const calls = signedIn()
    const { wrapper } = await mountAt('/en/agency/owners/owner-1/edit')

    await type(wrapper, 'company_name', '')
    await type(wrapper, 'email', 'not-an-email')
    await submit(wrapper)

    expect(wrapper.text()).toContain('Enter the name.')
    expect(wrapper.text()).toContain('Enter a valid email address.')
    expect(putCalls(calls)).toHaveLength(0)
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

    await type(wrapper, 'city', 'Bouaké')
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
