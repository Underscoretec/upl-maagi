import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, type VueWrapper } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import type { ApiOwner } from '../features/owners/types'
import {
  propertyToFormValues,
  toUpdatePropertyPayload,
} from '../features/properties/create/payload'
import { toPropertyManagers } from '../features/properties/staff'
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
  owner_type: 'individual',
  first_name: 'Awa',
  last_name: 'Koné',
  email: 'awa@example.com',
  phone: '+2250700000000',
  owner_code: 'P-00042',
  status: 'active',
  verification_status: 'verified',
  id_verification_status: 'verified',
  properties_count: 1,
}

const PROPERTY: ApiProperty = {
  id: 'property-1',
  title: 'Villa Test',
  description: 'Belle villa',
  property_type: 'villa',
  property_status: 'available',
  address: { street: 'Rue des Jardins', city: 'Abidjan', country: 'CI' },
  neighborhood: 'Cocody',
  city: 'Abidjan',
  country: 'CI',
  land_registry_ref: 'TF 1234/DK',
  owner_id: 'owner-1',
  is_multi_unit: false,
  property_code: 'VTEST-1',
  gps: { latitude: 5.36, longitude: -4.0083 },
  characteristics: {
    total_area: 120,
    bedrooms: 3,
    bathrooms: 2,
    floors: 2,
    parking_spaces: 1,
    condition: 'good',
    furnishing: 'semi_furnished',
    features: { has_pool: true, has_garden: false, additional_features: ['rooftop', 'attic'] },
    utilities: { water: true, electricity: true },
  },
  images: [
    { id: 'img-1', image_url: '/api/v1/files/f1/inline', is_primary: true, sort_order: 0 },
    { id: 'img-2', image_url: '/api/v1/files/f2/inline', is_primary: false, sort_order: 1 },
  ],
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
    'GET /properties': page([PROPERTY]),
    'GET /properties/property-1': ok({ property: PROPERTY }),
    'GET /owners': page([OWNER]),
    'GET /owners/owner-1': ok(OWNER),
    'GET /files/f1/inline': [200, 'image-1'],
    'GET /files/f2/inline': [200, 'image-2'],
    ...extra,
  })
}

const calls = (all: ReturnType<typeof mockApi>, route: string) =>
  all.filter((call) => call.route === route)

async function settle() {
  await new Promise((resolve) => setTimeout(resolve, 20))
  await flushPromises()
}

async function next(wrapper: VueWrapper) {
  await wrapper.get('[data-testid="property-form"]').trigger('submit')
  await vi.waitFor(() => {
    const button = wrapper.find('[data-testid="property-next"]')
    if (button.exists() && button.attributes('disabled') !== undefined) throw new Error('busy')
  })
  await settle()
}

const currentStep = (wrapper: VueWrapper) =>
  wrapper.get('[aria-current="step"]').attributes('data-testid')

async function openEdit() {
  const result = await mountAt('/en/agency/properties/property-1/edit')
  await vi.waitFor(() => result.wrapper.get('[data-testid="property-form"]'))
  return result
}

describe('property edit payload', () => {
  it('fills the form from the property', () => {
    expect(propertyToFormValues(PROPERTY)).toMatchObject({
      property_type: 'villa',
      title: 'Villa Test',
      unit_configuration: 'single',
      total_area: '120',
      bedrooms: '3',
      latitude: '5.36',
      street: 'Rue des Jardins',
      city: 'Abidjan',
      commune: 'Cocody',
      cadastral_reference: 'TF 1234/DK',
      owner_id: 'owner-1',
    })
    expect(propertyToFormValues(PROPERTY).features.sort()).toEqual(
      ['attic', 'electricity', 'furnished', 'has_pool', 'water'].sort(),
    )
  })

  it('keeps what the form does not show, and clears emptied text', () => {
    const values = {
      ...propertyToFormValues(PROPERTY),
      title: 'Villa Test II',
      cadastral_reference: '',
      features: ['furnished', 'has_garden', 'basement'],
    }
    const payload = toUpdatePropertyPayload(values, PROPERTY)
    expect(payload).toMatchObject({
      title: 'Villa Test II',
      land_registry_ref: '',
      neighborhood: 'Cocody',
      gps: { latitude: 5.36, longitude: -4.0083 },
    })
    expect(payload.characteristics).toMatchObject({
      total_area: 120,
      floors: 2,
      parking_spaces: 1,
      condition: 'good',
      // Still furnished: the level it had is kept.
      furnishing: 'semi_furnished',
    })
    expect(payload.characteristics.features).toMatchObject({
      has_pool: false,
      has_garden: true,
      // Extra features the form does not know stay; attic was unticked, basement ticked.
      additional_features: ['rooftop', 'basement'],
    })
    expect(payload.characteristics.utilities).toMatchObject({ water: false, electricity: false })
  })
})

describe('property manager', () => {
  it('offers only the active staff of the agency, by name', () => {
    const managers = toPropertyManagers([
      {
        id: 'u1',
        first_name: 'Koffi',
        last_name: 'Yao',
        ui_profile: 'property_dashboard',
        status: 'active',
      },
      { id: 'u2', first_name: 'Awa', last_name: 'Koné', ui_profile: 'AGENCY_DASHBOARD' },
      // Accounts the agency also holds, never managers:
      {
        id: 'u3',
        first_name: 'Mory',
        last_name: 'Diaby',
        ui_profile: 'owner_portal',
        status: 'active',
      },
      { id: 'u4', first_name: 'Aya', ui_profile: 'renter_portal', status: 'active' },
      { id: 'u5', first_name: 'Ibrahim', ui_profile: 'vendor_portal', status: 'active' },
      // Not working at the agency any more, or not yet.
      { id: 'u6', first_name: 'Jean', ui_profile: 'agency_dashboard', status: 'suspended' },
      { id: 'u7', first_name: 'Marie', ui_profile: 'agency_dashboard', status: 'pending' },
      // No name at all: nothing to show.
      { id: 'u8', ui_profile: 'agency_dashboard', status: 'active' },
    ])
    expect(managers).toEqual([
      { id: 'u2', name: 'Awa Koné' },
      { id: 'u1', name: 'Koffi Yao' },
    ])
  })

  it('assigns or changes the manager, and never sends one that did not change', () => {
    const values = propertyToFormValues(PROPERTY)
    expect(values.manager_id).toBe(PROPERTY.manager_id ?? '')
    expect(toUpdatePropertyPayload(values, PROPERTY)).not.toHaveProperty('manager_id')
    expect(toUpdatePropertyPayload({ ...values, manager_id: 'user-7' }, PROPERTY)).toMatchObject({
      manager_id: 'user-7',
    })
    // The API cannot remove a manager: an empty choice sends nothing.
    expect(toUpdatePropertyPayload({ ...values, manager_id: '' }, PROPERTY)).not.toHaveProperty(
      'manager_id',
    )
  })
})

describe('edit property page', () => {
  it('opens from the pencil on the property card', async () => {
    signedIn()
    const { wrapper } = await mountAt('/en/agency/properties')

    await vi.waitFor(() => wrapper.get('[data-testid="edit-property"]'))
    await wrapper.get('[data-testid="edit-property"]').trigger('click')
    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('agency.properties.edit'), {
      timeout: 5000, // first visit compiles the lazy page
    })
    expect(router.currentRoute.value.params.id).toBe('property-1')
  })

  it('hides the pencil and refuses the page without properties:update', async () => {
    signedIn({}, ['properties:read', 'owners:read'])
    const { wrapper } = await mountAt('/en/agency/properties')
    await vi.waitFor(() => wrapper.get('[data-testid="property-card"]'))
    expect(wrapper.find('[data-testid="edit-property"]').exists()).toBe(false)

    await router.push('/en/agency/properties/property-1/edit')
    await flushPromises()
    expect(wrapper.find('[data-testid="property-form"]').exists()).toBe(false)
  })

  it('fills the form and locks what cannot change', async () => {
    signedIn()
    const { wrapper } = await openEdit()

    expect(wrapper.get<HTMLInputElement>('input[name="title"]').element.value).toBe('Villa Test')
    expect(wrapper.get('[data-testid="property-type"]').attributes('disabled')).toBeDefined()
    expect(wrapper.get('[data-testid="property-type"]').text()).toContain('Villa')
    expect(
      wrapper.get('[data-testid="unit-configuration-multiple"]').attributes('disabled'),
    ).toBeDefined()
    expect(wrapper.text()).toContain('cannot be changed after creation')
    expect(wrapper.find('[data-testid="property-draft"]').exists()).toBe(false)

    await next(wrapper)
    expect(currentStep(wrapper)).toBe('step-owner')
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="owner-locked"]').text()).toContain('Awa Koné'),
    )
    expect(wrapper.find('[data-testid="owner-search"]').exists()).toBe(false)
  })

  it("shows the property's manager on the owner step, and says it cannot be removed", async () => {
    signedIn({
      'GET /properties/property-1': ok({ property: { ...PROPERTY, manager_id: 'user-9' } }),
      'GET /users': ok({
        items: [
          {
            id: 'user-1',
            first_name: 'Awa',
            last_name: 'Traoré',
            ui_profile: 'agency_dashboard',
            status: 'active',
          },
          {
            id: 'user-5',
            first_name: 'Mory',
            last_name: 'Diaby',
            ui_profile: 'owner_portal',
            status: 'active',
          },
        ],
        total: 2,
        page: 1,
        page_size: 100,
        total_pages: 1,
        has_next: false,
        has_previous: false,
      }),
      // Not in the list (e.g. left the agency): found by id for the name.
      'GET /users/user-9': ok({ id: 'user-9', first_name: 'Koffi', last_name: 'Yao' }),
    })
    const { wrapper } = await openEdit()
    await next(wrapper)
    expect(currentStep(wrapper)).toBe('step-owner')
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="property-manager-select"]').text()).toContain('Koffi Yao'),
    )
    expect(wrapper.get('[data-testid="owner-locked"]').text()).toContain(
      'The manager can be changed, but not removed.',
    )
  })

  it('shows the saved photos when their thumbnails are the storage server address', async () => {
    const thumb = 'http://garage:3902/maagi-storage/tenants//general/thumb_1.jpg'
    const all = signedIn({
      'GET /properties/property-1': ok({
        property: {
          ...PROPERTY,
          images: PROPERTY.images!.map((image) => ({ ...image, thumbnail_url: thumb })),
        },
      }),
    })
    const { wrapper } = await openEdit()
    await next(wrapper)
    await next(wrapper)
    expect(currentStep(wrapper)).toBe('step-features')

    await vi.waitFor(() => expect(calls(all, 'GET /files/f2/inline')).toHaveLength(1))
    await settle()
    const sources = wrapper.findAll('[data-testid="photo"] img').map((img) => img.attributes('src'))
    expect(sources).toEqual(['blob:photo', 'blob:photo'])
  })

  it('saves the changes and the photo changes, then confirms', async () => {
    const updated = { ...PROPERTY, title: 'Villa Test II' }
    const all = signedIn({
      'PUT /properties/property-1': ok({ property: updated }),
      'DELETE /properties/property-1/files/img-1': ok({}),
      'PATCH /properties/property-1/images/img-2/primary': ok({}),
    })
    const { wrapper } = await openEdit()

    const title = wrapper.get('input[name="title"]')
    await title.setValue('Villa Test II')
    await title.trigger('blur')
    await settle()
    await next(wrapper)
    await next(wrapper)
    expect(currentStep(wrapper)).toBe('step-features')

    // The two photos load through the API (token in the header), then the cover goes.
    await vi.waitFor(() => expect(calls(all, 'GET /files/f1/inline')).toHaveLength(1))
    expect(wrapper.findAll('[data-testid="photo"]')).toHaveLength(2)
    await wrapper.findAll('[data-testid="photo-remove"]')[0]!.trigger('click')
    await settle()
    await next(wrapper)

    await wrapper.get('[data-testid="confirm-accurate"]').trigger('click')
    await settle()
    expect(wrapper.get('[data-testid="property-next"]').text()).toContain('Save changes')
    await next(wrapper)

    expect(lastCall(calls(all, 'PUT /properties/property-1'))?.body).toMatchObject({
      title: 'Villa Test II',
      city: 'Abidjan',
      characteristics: { total_area: 120, floors: 2 },
    })
    expect(calls(all, 'DELETE /properties/property-1/files/img-1')).toHaveLength(1)
    expect(calls(all, 'PATCH /properties/property-1/images/img-2/primary')).toHaveLength(1)
    expect(calls(all, 'POST /properties')).toHaveLength(0)
    // Not a draft: the status is left alone.
    expect(calls(all, 'PATCH /properties/property-1/status')).toHaveLength(0)

    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('agency.properties'))
    await flushPromises()
    expect(wrapper.get('[data-testid="property-notice"]').text()).toContain(
      'Villa Test II was updated.',
    )
  })

  it('says when the property does not exist', async () => {
    signedIn({ 'GET /properties/property-1': fail(404, 'not_found') })
    const { wrapper } = await mountAt('/en/agency/properties/property-1/edit')

    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="property-load-error"]').text()).toContain(
        'This property no longer exists.',
      ),
    )
    expect(wrapper.find('[data-testid="property-form"]').exists()).toBe(false)
  })

  it('speaks French', async () => {
    signedIn()
    const { wrapper } = await mountAt('/fr/agency/properties/property-1/edit')
    await vi.waitFor(() => wrapper.get('[data-testid="property-form"]'))

    expect(wrapper.text()).toContain('ne peuvent plus être modifiés après la création')
  })
})

describe('publishing a draft from the edit form', () => {
  const DRAFT: ApiProperty = { ...PROPERTY, property_status: 'draft' }
  const PUBLISHED: ApiProperty = { ...PROPERTY, property_status: 'available' }
  const EDITOR = ['properties:read', 'properties:update', 'owners:read']

  function draftApi(extra: Handlers = {}, permissions?: string[]) {
    return signedIn(
      {
        'GET /properties/property-1': ok({ property: DRAFT }),
        'PUT /properties/property-1': ok({ property: DRAFT }),
        'PATCH /properties/property-1/status': ok({ property: PUBLISHED }),
        ...extra,
      },
      permissions,
    )
  }

  /** Description, owner, features, then the review with the box ticked. */
  async function toReview(wrapper: VueWrapper) {
    await next(wrapper)
    await next(wrapper)
    await next(wrapper)
    expect(currentStep(wrapper)).toBe('step-review')
    await wrapper.get('[data-testid="confirm-accurate"]').trigger('click')
    await settle()
  }

  it('saves, then publishes the draft', async () => {
    const all = draftApi()
    const { wrapper } = await openEdit()
    await toReview(wrapper)
    expect(wrapper.get('[data-testid="property-next"]').text()).toContain('Save and publish')
    await next(wrapper)

    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('agency.properties'))
    const order = all.map((call) => call.route)
    expect(order.indexOf('PUT /properties/property-1')).toBeLessThan(
      order.indexOf('PATCH /properties/property-1/status'),
    )
    expect(lastCall(calls(all, 'PATCH /properties/property-1/status'))?.body).toEqual({
      status: 'available',
      reason: 'Published',
    })
    await flushPromises()
    expect(wrapper.get('[data-testid="property-notice"]').text()).toContain(
      'Villa Test was saved and published.',
    )
  })

  it('keeps it a draft with "Save as draft"', async () => {
    const all = draftApi()
    const { wrapper } = await openEdit()
    await wrapper.get('[data-testid="property-draft"]').trigger('click')

    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('agency.properties'))
    expect(calls(all, 'PUT /properties/property-1')).toHaveLength(1)
    expect(calls(all, 'PATCH /properties/property-1/status')).toHaveLength(0)
  })

  it('only saves, and says who can publish, without properties:approve', async () => {
    const all = draftApi({}, EDITOR)
    const { wrapper } = await openEdit()
    await toReview(wrapper)
    expect(wrapper.get('[data-testid="property-next"]').text()).toContain('Save changes')
    expect(wrapper.get('[data-testid="property-publish-hint"]').text()).toContain(
      'Only someone allowed to approve properties can publish it.',
    )
    await next(wrapper)

    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('agency.properties'))
    expect(calls(all, 'PATCH /properties/property-1/status')).toHaveLength(0)
  })

  it('stays on the form when the save worked but publishing did not', async () => {
    const all = draftApi({ 'PATCH /properties/property-1/status': fail(500, 'internal_error') })
    const { wrapper } = await openEdit()
    await toReview(wrapper)
    await next(wrapper)

    await vi.waitFor(() => wrapper.get('[data-testid="property-form-error"]'))
    expect(wrapper.get('[data-testid="property-form-error"]').text()).toContain(
      'Your changes to Villa Test were saved, but it could not be published.',
    )
    expect(calls(all, 'PUT /properties/property-1')).toHaveLength(1)
    expect(router.currentRoute.value.name).toBe('agency.properties.edit')
  })
})
