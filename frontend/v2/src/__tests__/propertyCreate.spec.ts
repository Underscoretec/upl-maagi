import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, type VueWrapper } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import type { ApiOwner } from '../features/owners/types'
import { propertyErrorTarget, toCreatePropertyPayload } from '../features/properties/create/payload'
import { MAX_PHOTO_BYTES, screenPhotos } from '../features/properties/create/photos'
import { EMPTY_PROPERTY } from '../features/properties/create/schema'
import type { ApiProperty } from '../features/properties/types'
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
  // jsdom has neither: the select scrolls its active item, the photo picker previews files.
  Element.prototype.scrollIntoView = vi.fn<() => void>()
  vi.stubGlobal(
    'URL',
    Object.assign(URL, {
      createObjectURL: vi.fn<(blob: Blob) => string>(() => 'blob:photo'),
      revokeObjectURL: vi.fn<(url: string) => void>(),
    }),
  )
})

afterEach(() => {
  applyBrand(null)
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

// Invented people and places (docs/DEVELOPMENT_GUIDE.md §16).
const OWNER: ApiOwner = {
  id: 'owner-1',
  created_at: '2026-01-10T09:00:00Z',
  updated_at: '2026-11-04T09:00:00Z',
  owner_type: 'joint_tenancy',
  first_name: '',
  last_name: '',
  company_name: 'Indivision Test',
  manager_name: 'Yao Kouadio',
  email: 'indivision@example.com',
  phone: '+2250700000000',
  owner_code: 'P-00042',
  status: 'active',
  verification_status: 'pending',
  id_verification_status: 'pending',
  properties_count: 1,
}

const CREATED: ApiProperty = {
  id: 'property-9',
  title: 'Résidence Test',
  property_type: 'villa',
  property_status: 'available',
  address: { street: 'Rue des Jardins', city: 'Abidjan', country: 'CI' },
  neighborhood: 'Cocody',
  city: 'Abidjan',
  characteristics: { total_area: 120, bedrooms: 3, bathrooms: 2 },
  owner_id: 'owner-1',
  is_multi_unit: false,
}

const page = <T>(items: T[]) =>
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

/** A returning agency user with the given permissions; one owner, no properties yet. */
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
    'GET /tenants/current': ok({
      id: 'tenant-1',
      name: 'KCRA Homes',
      currency: 'XOF',
      country: 'CI',
    }),
    'GET /owners': page([OWNER]),
    'GET /properties': page<ApiProperty>([]),
    ...extra,
  })
}

const calls = (all: ReturnType<typeof mockApi>, route: string) =>
  all.filter((call) => call.route === route)

/** vee-validate validates on a short timer: let it run, then let the DOM catch up. */
async function settle() {
  await new Promise((resolve) => setTimeout(resolve, 20))
  await flushPromises()
}

async function type(wrapper: VueWrapper, selector: string, value: string) {
  const input = wrapper.get(selector)
  await input.setValue(value)
  await input.trigger('blur')
  await settle()
}

async function chooseType(wrapper: VueWrapper, propertyType: string) {
  await wrapper.get('[data-testid="property-type"]').trigger('keydown', { key: 'Enter' })
  await flushPromises()
  document
    .querySelector(`[data-testid="property-type-${propertyType}"]`)!
    .dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
  await settle()
}

async function next(wrapper: VueWrapper) {
  await wrapper.get('[data-testid="property-form"]').trigger('submit')
  await vi.waitFor(() => {
    // Gone: the page saved and left.
    const button = wrapper.find('[data-testid="property-next"]')
    if (button.exists() && button.attributes('disabled') !== undefined) throw new Error('busy')
  })
  await settle()
}

const currentStep = (wrapper: VueWrapper) =>
  wrapper.get('[aria-current="step"]').attributes('data-testid')

async function fillDescription(wrapper: VueWrapper) {
  await chooseType(wrapper, 'villa')
  await type(wrapper, 'input[name="title"]', 'Résidence Test')
  await type(wrapper, 'input[name="total_area"]', '120,5')
  await type(wrapper, 'input[name="bedrooms"]', '3')
  await type(wrapper, 'input[name="street"]', 'Rue des Jardins')
  await type(wrapper, 'input[name="city"]', 'Abidjan')
  await type(wrapper, 'input[name="commune"]', 'Cocody')
}

async function pickOwner(wrapper: VueWrapper) {
  await vi.waitFor(() => wrapper.get('[data-testid="owner-option-owner-1"]'))
  await wrapper.get('[data-testid="owner-option-owner-1"]').trigger('click')
  await settle()
}

async function addPhotos(wrapper: VueWrapper, files: File[]) {
  const input = wrapper.get<HTMLInputElement>('[data-testid="photo-input"]')
  Object.defineProperty(input.element, 'files', { value: files, configurable: true })
  await input.trigger('change')
  await settle()
}

const photo = (name: string, size = 1000, mime = 'image/jpeg') =>
  new File([new Uint8Array(size)], name, { type: mime })

describe('new property payload', () => {
  it('sends the manager only when one was chosen', () => {
    const base = { ...EMPTY_PROPERTY, property_type: 'land', title: 'Terrain' }
    expect(toCreatePropertyPayload(base)).not.toHaveProperty('manager_id')
    expect(toCreatePropertyPayload({ ...base, manager_id: 'user-9' })).toMatchObject({
      manager_id: 'user-9',
    })
  })

  it('sends the API fields, numbers as numbers, and features by name', () => {
    const payload = toCreatePropertyPayload({
      ...EMPTY_PROPERTY,
      property_type: 'villa',
      title: ' Résidence Test ',
      total_area: '120,5',
      bedrooms: '3',
      year_built: '2015',
      latitude: '5.36',
      longitude: '-4.0083',
      street: 'Rue des Jardins',
      city: 'Abidjan',
      commune: 'Cocody',
      landmark: 'Opposite the pharmacy',
      cadastral_reference: 'TF 1234/DK',
      owner_id: 'owner-1',
      features: ['furnished', 'has_pool', 'basement', 'water'],
      virtual_tour_url: 'https://example.com/tour',
    })
    expect(payload).toMatchObject({
      title: 'Résidence Test',
      property_type: 'villa',
      owner_id: 'owner-1',
      is_multi_unit: false,
      address: { street: 'Rue des Jardins', city: 'Abidjan', country: 'CI' },
      city: 'Abidjan',
      country: 'CI',
      neighborhood: 'Cocody',
      land_registry_ref: 'TF 1234/DK',
      gps: { latitude: 5.36, longitude: -4.0083 },
      landmark: 'Opposite the pharmacy',
      virtual_tour_url: 'https://example.com/tour',
      characteristics: {
        total_area: 120.5,
        bedrooms: 3,
        bathrooms: 0,
        year_built: 2015,
        furnishing: 'fully_furnished',
      },
    })
    expect(payload.characteristics?.features).toMatchObject({
      has_pool: true,
      has_garden: false,
      additional_features: ['basement'],
    })
    expect(payload.characteristics?.utilities).toMatchObject({ water: true, gas: false })
    expect(payload).not.toHaveProperty('status')
  })

  it('marks a draft, and leaves out the characteristics without an area', () => {
    const draft = toCreatePropertyPayload(
      { ...EMPTY_PROPERTY, property_type: 'land', title: 'Terrain' },
      { draft: true },
    )
    expect(draft.status).toBe('draft')
    expect(draft).not.toHaveProperty('characteristics')
    expect(draft).not.toHaveProperty('gps')
  })

  it('puts known backend errors on their field and step', () => {
    expect(
      propertyErrorTarget(500, 'internal_error', 'failed to create property: owner ID is required'),
    ).toEqual({
      field: 'owner_id',
      key: 'properties.create.validation.ownerRequired',
      step: 'owner',
    })
    expect(
      propertyErrorTarget(
        400,
        'bad_request',
        "Key: 'CreatePropertyRequest.City' Error:Field validation for 'City' failed on the 'required' tag",
      ),
    ).toMatchObject({ field: 'city', step: 'description' })
    expect(propertyErrorTarget(409, 'entitlement.quota_exceeded', undefined)).toEqual({
      key: 'properties.create.errors.quota',
    })
    expect(propertyErrorTarget(500, 'internal_error', 'boom')).toEqual({
      key: 'properties.create.errors.generic',
    })
  })

  it('refuses photos of the wrong type, too big, or over the limit', () => {
    const { accepted, rejected } = screenPhotos(
      [
        photo('a.jpg'),
        photo('b.pdf', 10, 'application/pdf'),
        photo('c.png', MAX_PHOTO_BYTES + 1, 'image/png'),
        photo('d.webp', 10, 'image/webp'),
      ],
      4,
    )
    expect(accepted.map((f) => f.name)).toEqual(['a.jpg'])
    expect(rejected).toEqual([
      { name: 'b.pdf', reason: 'type' },
      { name: 'c.png', reason: 'size' },
      { name: 'd.webp', reason: 'count' },
    ])
  })
})

describe('new property page', () => {
  it('opens from the Add property menu', async () => {
    signedIn()
    const { wrapper } = await mountAt('/en/agency/properties')

    await wrapper.get('[data-testid="add-property"]').trigger('keydown', { key: 'Enter' })
    await flushPromises()
    document.querySelector<HTMLElement>('[data-testid="new-property"]')!.click()
    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('agency.properties.new'), {
      timeout: 5000, // first visit compiles the lazy page
    })
    await vi.waitFor(() => wrapper.get('[data-testid="property-form"]'))

    expect(currentStep(wrapper)).toBe('step-description')
    expect(wrapper.get('[aria-current="page"]').text()).toContain('Properties')
  })

  it('hides New property and refuses the page without properties:create', async () => {
    signedIn({}, ['properties:read'])
    const { wrapper } = await mountAt('/en/agency/properties')

    await wrapper.get('[data-testid="add-property"]').trigger('keydown', { key: 'Enter' })
    await flushPromises()
    expect(document.querySelector('[data-testid="new-property"]')).toBeNull()

    await router.push('/en/agency/properties/new')
    await flushPromises()
    expect(wrapper.find('[data-testid="property-form"]').exists()).toBe(false)
  })

  it('checks the description step before moving on', async () => {
    signedIn()
    const { wrapper } = await mountAt('/en/agency/properties/new')

    await next(wrapper)

    expect(currentStep(wrapper)).toBe('step-description')
    const text = wrapper.text()
    expect(text).toContain('Choose a property type.')
    expect(text).toContain('Enter a title.')
    expect(text).toContain('Enter the area in m² (more than 0).')
    expect(text).toContain('Enter the city.')
    expect(text).toContain('Give at least one: street, cadastral reference')
  })

  it('makes buildings multi-unit', async () => {
    signedIn()
    const { wrapper } = await mountAt('/en/agency/properties/new')

    await chooseType(wrapper, 'building')

    const single = wrapper.get('[data-testid="unit-configuration-single"]')
    expect(single.attributes('disabled')).toBeDefined()
    expect(
      wrapper.get('[data-testid="unit-configuration-multiple"]').attributes('data-state'),
    ).toBe('checked')
  })

  it('needs an owner, then creates the property, uploads the photos and confirms', async () => {
    const all = signedIn({
      'POST /properties': () => [
        201,
        { success: true, message: 'OK', data: { property: CREATED } },
      ],
      'POST /properties/property-9/images': ok({}),
    })
    const { wrapper } = await mountAt('/en/agency/properties/new')

    await fillDescription(wrapper)
    await next(wrapper)
    expect(currentStep(wrapper)).toBe('step-owner')

    await next(wrapper)
    expect(wrapper.text()).toContain('Choose the owner.')
    await pickOwner(wrapper)
    expect(wrapper.get('[data-testid="owner-summary"]').text()).toContain('Yao Kouadio')
    await next(wrapper)
    expect(currentStep(wrapper)).toBe('step-features')

    await wrapper.get('[data-testid="feature-has_pool"]').trigger('click')
    await addPhotos(wrapper, [photo('front.jpg'), photo('garden.jpg')])
    expect(wrapper.findAll('[data-testid="photo"]')).toHaveLength(2)
    await next(wrapper)
    expect(currentStep(wrapper)).toBe('step-review')
    expect(wrapper.get('[data-testid="review-basics"]').text()).toContain('Résidence Test')

    // The review must be confirmed.
    await next(wrapper)
    expect(wrapper.text()).toContain('Confirm the information is accurate to submit.')
    expect(calls(all, 'POST /properties')).toHaveLength(0)

    await wrapper.get('[data-testid="confirm-accurate"]').trigger('click')
    await settle()
    await next(wrapper)

    expect(lastCall(calls(all, 'POST /properties'))?.body).toMatchObject({
      title: 'Résidence Test',
      property_type: 'villa',
      owner_id: 'owner-1',
      city: 'Abidjan',
      neighborhood: 'Cocody',
      characteristics: { total_area: 120.5, bedrooms: 3 },
    })
    const uploads = calls(all, 'POST /properties/property-9/images')
    expect(uploads).toHaveLength(2)
    const first = uploads[0]!.body as FormData
    expect((first.get('image') as File).name).toBe('front.jpg')
    expect(first.get('is_primary')).toBe('true')
    expect((uploads[1]!.body as FormData).get('is_primary')).toBe('false')

    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('agency.properties'))
    await flushPromises()
    expect(wrapper.get('[data-testid="property-notice"]').text()).toContain(
      'Résidence Test was created.',
    )
  })

  it('keeps the property when a photo fails, and says so', async () => {
    signedIn({
      'POST /properties': ok({ property: CREATED }),
      'POST /properties/property-9/images': fail(500, 'internal_error'),
    })
    const { wrapper } = await mountAt('/en/agency/properties/new')

    await fillDescription(wrapper)
    await next(wrapper)
    await pickOwner(wrapper)
    await next(wrapper)
    await addPhotos(wrapper, [photo('front.jpg')])
    await next(wrapper)
    await wrapper.get('[data-testid="confirm-accurate"]').trigger('click')
    await settle()
    await next(wrapper)

    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('agency.properties'))
    await flushPromises()
    expect(wrapper.get('[data-testid="property-notice"]').text()).toContain(
      '1 photo could not be uploaded.',
    )
  })

  it('takes the user back to the step a server error belongs to', async () => {
    signedIn({
      'POST /properties': fail(
        500,
        'internal_error',
        'failed to create property: owner ID is required',
      ),
    })
    const { wrapper } = await mountAt('/en/agency/properties/new')

    await fillDescription(wrapper)
    await next(wrapper)
    await pickOwner(wrapper)
    await next(wrapper)
    await next(wrapper)
    await wrapper.get('[data-testid="confirm-accurate"]').trigger('click')
    await settle()
    await next(wrapper)

    await vi.waitFor(() => expect(currentStep(wrapper)).toBe('step-owner'))
    expect(wrapper.text()).toContain('Choose the owner.')
  })

  it('saves a draft with only a type and a title', async () => {
    const all = signedIn({ 'POST /properties': ok({ property: CREATED }) })
    const { wrapper } = await mountAt('/en/agency/properties/new')

    await wrapper.get('[data-testid="property-draft"]').trigger('click')
    await settle()
    expect(wrapper.text()).toContain('Choose a property type.')
    expect(calls(all, 'POST /properties')).toHaveLength(0)

    await chooseType(wrapper, 'land')
    await type(wrapper, 'input[name="title"]', 'Terrain Test')
    await wrapper.get('[data-testid="property-draft"]').trigger('click')

    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('agency.properties'))
    expect(lastCall(calls(all, 'POST /properties'))?.body).toMatchObject({
      title: 'Terrain Test',
      property_type: 'land',
      status: 'draft',
    })
    await flushPromises()
    expect(wrapper.get('[data-testid="property-notice"]').text()).toContain('was saved as a draft.')
  })

  it("puts a new property in the agency's own country, from GET /tenants/current", async () => {
    const all = signedIn({
      'GET /tenants/current': ok({
        id: 'tenant-1',
        name: 'Teranga',
        currency: 'XOF',
        country: 'sn',
      }),
      'POST /properties': ok({ property: CREATED }),
    })
    const { wrapper } = await mountAt('/en/agency/properties/new')

    await chooseType(wrapper, 'land')
    await type(wrapper, 'input[name="title"]', 'Terrain Test')
    await wrapper.get('[data-testid="property-draft"]').trigger('click')

    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('agency.properties'))
    // Lower case from the API is normalised: the country is a two-letter capital code.
    expect(lastCall(calls(all, 'POST /properties'))?.body).toMatchObject({ country: 'SN' })
  })

  it('saves nothing, and says why, when the agency cannot be loaded', async () => {
    const all = signedIn({
      'GET /tenants/current': fail(500, 'server_error'),
      'POST /properties': ok({ property: CREATED }),
    })
    const { wrapper } = await mountAt('/en/agency/properties/new')

    await chooseType(wrapper, 'land')
    await type(wrapper, 'input[name="title"]', 'Terrain Test')
    await wrapper.get('[data-testid="property-draft"]').trigger('click')
    await settle()

    await vi.waitFor(() =>
      expect(wrapper.text()).toContain("agency's currency could not be loaded"),
    )
    expect(calls(all, 'POST /properties')).toHaveLength(0)
    expect(router.currentRoute.value.name).toBe('agency.properties.new')
  })

  it('creates an owner on the spot and picks it', async () => {
    const created = {
      ...OWNER,
      id: 'owner-2',
      company_name: 'Baobab Immobilier',
      owner_type: 'company',
    }
    const all = signedIn({ 'POST /owners': ok(created) })
    const { wrapper } = await mountAt('/en/agency/properties/new')

    await fillDescription(wrapper)
    await next(wrapper)
    await wrapper.get('[data-testid="new-owner"]').trigger('click')
    await flushPromises()

    const dialog = () => document.querySelector<HTMLElement>('[data-testid="owner-quick-create"]')!
    const field = (name: string) =>
      dialog().querySelector<HTMLInputElement>(`input[name="${name}"]`)!
    const set = async (name: string, value: string) => {
      field(name).value = value
      field(name).dispatchEvent(new Event('input'))
      await settle()
    }
    await set('first_name', 'Awa')
    await set('last_name', 'Koné')
    await set('email', 'awa@example.com')
    dialog().querySelector<HTMLElement>('[data-testid="quick-owner-submit"]')!.click()
    await settle()
    expect(dialog().textContent).toContain('Enter a phone number.')

    await set('phone', '+225 07 00 00 00 00')
    dialog().querySelector<HTMLElement>('[data-testid="quick-owner-submit"]')!.click()
    await vi.waitFor(() => expect(calls(all, 'POST /owners')).toHaveLength(1))
    expect(lastCall(calls(all, 'POST /owners'))?.body).toMatchObject({
      owner_type: 'individual',
      first_name: 'Awa',
      phone: '+225 07 00 00 00 00',
      send_invitation: true,
    })

    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="owner-summary"]').text()).toContain('Baobab Immobilier'),
    )
    await next(wrapper)
    expect(currentStep(wrapper)).toBe('step-features')
  })

  it('picks an owner created on the spot even when its invitation failed, and says so', async () => {
    const created = {
      ...OWNER,
      id: 'owner-2',
      company_name: 'Baobab Immobilier',
      owner_type: 'company',
      invitation_status: 'failed',
      invitation_error: 'smtp timeout',
    }
    signedIn({ 'POST /owners': ok(created) })
    const { wrapper } = await mountAt('/en/agency/properties/new')

    await fillDescription(wrapper)
    await next(wrapper)
    await wrapper.get('[data-testid="new-owner"]').trigger('click')
    await flushPromises()
    const dialog = () => document.querySelector<HTMLElement>('[data-testid="owner-quick-create"]')!
    const set = async (name: string, value: string) => {
      const input = dialog().querySelector<HTMLInputElement>(`input[name="${name}"]`)!
      input.value = value
      input.dispatchEvent(new Event('input'))
      await settle()
    }
    await set('first_name', 'Awa')
    await set('last_name', 'Koné')
    await set('email', 'awa@example.com')
    await set('phone', '+225 07 00 00 00 00')
    dialog().querySelector<HTMLElement>('[data-testid="quick-owner-submit"]')!.click()

    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="owner-summary"]').text()).toContain('Baobab Immobilier'),
    )
    const warning = wrapper.get('[data-testid="owner-invitation-failed"]').text()
    expect(warning).toContain('The portal invitation could not be sent.')
    expect(warning).not.toContain('smtp')
  })

  it('speaks French', async () => {
    signedIn()
    const { wrapper } = await mountAt('/fr/agency/properties/new')

    expect(wrapper.text()).toContain('Informations de base')
    expect(wrapper.text()).toContain('Suivant')
    expect(
      wrapper.get<HTMLInputElement>('[data-testid="property-country"]').element.value,
    ).toContain('Ivoire')
  })

  it('maps the 400 rule codes to a field or a message, never the backend text', () => {
    expect(propertyErrorTarget(400, 'validation.title', 'x')).toMatchObject({
      field: 'title',
      key: 'properties.create.validation.titleRequired',
    })
    expect(propertyErrorTarget(400, 'validation.owner_id', undefined)).toMatchObject({
      field: 'owner_id',
      key: 'properties.create.validation.ownerRequired',
    })
    expect(propertyErrorTarget(400, 'property_draft_incomplete', undefined)).toEqual({
      key: 'properties.create.errors.draftIncomplete',
    })
    // A field the form does not know, and a code on the wrong status.
    expect(propertyErrorTarget(400, 'validation.price_range', undefined)).toEqual({
      key: 'properties.create.errors.invalid',
    })
    expect(propertyErrorTarget(500, 'validation.title', undefined)).toEqual({
      key: 'properties.create.errors.generic',
    })
  })
})
