import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, type VueWrapper } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import type { ApiOwner } from '../features/owners/types'
import type { ApiEngagement, ApiLease } from '../features/properties/detail/api'
import { safeExternalUrl } from '../features/properties/display'
import type { ApiProperty, ApiUnit } from '../features/properties/types'
import { applyBrand } from '../lib/brand'
import { authResponse, fail, mockApi, mountAt, ok, router, setBrowserLanguages } from './helpers'

beforeEach(() => {
  localStorage.clear()
  setBrowserLanguages(['en-US'])
  // jsdom has neither: the select scrolls its active item, photos become object URLs.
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
  created_at: '2023-01-01T09:00:00Z',
  owner_type: 'individual',
  first_name: 'Mory',
  last_name: 'Diaby',
  email: 'mory@example.com',
  phone: '+225 07 00 00 00 00',
  owner_code: 'P-00042',
  status: 'active',
  verification_status: 'verified',
  id_verification_status: 'verified',
  properties_count: 1,
}

const PROPERTY: ApiProperty = {
  id: 'property-1',
  title: 'Villa Magnin',
  description: 'Une belle villa avec piscine.',
  property_type: 'villa',
  property_status: 'fully_rented',
  address: { street: 'Angré Bessikoi', city: 'Abidjan', country: 'CI' },
  neighborhood: 'Cocody',
  city: 'Abidjan',
  country: 'CI',
  owner_id: 'owner-1',
  manager_id: 'user-9',
  is_multi_unit: false,
  property_code: 'VF3W4-7VLKA-E',
  gps: { latitude: 5.36, longitude: -4.0083 },
  characteristics: {
    total_area: 450,
    bedrooms: 3,
    bathrooms: 3,
    year_built: 2000,
    furnishing: 'semi_furnished',
    features: { has_pool: true, has_garden: false, additional_features: ['rooftop'] },
    utilities: { water: true },
  },
  images: [{ id: 'img-1', image_url: '/api/v1/files/f1/inline', is_primary: true, sort_order: 0 }],
  documents: [
    {
      id: 'doc-1',
      document_type: 'title_deed',
      title: 'Titre foncier 2023',
      file_name: 'titre.pdf',
      file_size: 2048,
      file_url: '/api/v1/files/d1/inline',
      uploaded_at: '2026-03-02T10:00:00Z',
      is_verified: true,
    },
  ],
}

const UNITS: ApiUnit[] = [
  {
    id: 'u1',
    unit_number: '101',
    unit_type: 'apartment',
    bedrooms: 2,
    bathrooms: 1,
    status: 'rented',
  },
  {
    id: 'u2',
    unit_number: '102',
    unit_type: 'apartment',
    bedrooms: 2,
    bathrooms: 1,
    status: 'rented',
    current_lease: {
      lease_id: 'lease-1',
      status: 'active',
      renter_name: 'Aya Traoré',
      start_date: '2026-01-01T00:00:00Z',
      end_date: '2026-12-31T00:00:00Z',
      move_in_date: '2025-12-20T00:00:00Z',
      monthly_rent: 250_000,
      balance: 0,
      currency: 'XOF',
    },
  },
  {
    id: 'u3',
    unit_number: '103',
    unit_type: 'studio',
    bedrooms: 1,
    bathrooms: 1,
    status: 'available',
  },
  {
    id: 'u4',
    unit_number: '104',
    unit_type: 'studio',
    bedrooms: 1,
    bathrooms: 1,
    status: 'available',
  },
]

const RENTAL: ApiEngagement = {
  id: 'eng-1',
  engagement_type: 'rental',
  status: 'active',
  start_date: '2026-01-01T00:00:00Z',
  commission_rate: 10,
  created_at: '2026-01-01T00:00:00Z',
}

const LEASE: ApiLease = {
  id: 'lease-1',
  lease_number: 'BAIL-0001',
  renter: { full_name: 'Aya Traoré' },
  monthly_rent: { amount: 250000, currency: 'XOF' },
  start_date: '2026-01-01T00:00:00Z',
  end_date: '2026-12-31T00:00:00Z',
  status: 'active',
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
    'GET /properties': page([PROPERTY]),
    'GET /properties/property-1': ok({ property: PROPERTY }),
    'GET /properties/property-1/engagements': ok([RENTAL]),
    'GET /owners': page([OWNER]),
    'GET /owners/owner-1': ok(OWNER),
    'GET /users/user-9': ok({ id: 'user-9', first_name: 'Koffi', last_name: 'Yao' }),
    'GET /files/f1/inline': [200, 'image-1'],
    'GET /leases': page([LEASE]),
    'GET /expenses': page([]),
    ...extra,
  })
}

async function settle() {
  await new Promise((resolve) => setTimeout(resolve, 20))
  await flushPromises()
}

async function openDetail(path = '/en/agency/properties/property-1') {
  const result = await mountAt(path)
  await vi.waitFor(() => result.wrapper.get('[data-testid="property-detail"]'))
  await settle()
  return result
}

async function openTab(wrapper: VueWrapper, tab: string) {
  // Reka's tabs switch on mousedown (left button), not click.
  await wrapper.get(`[data-testid="tab-${tab}"]`).trigger('mousedown', { button: 0 })
  await settle()
}

describe('property detail page', () => {
  it('opens from the list and shows the property, its owner and manager', async () => {
    signedIn()
    const { wrapper } = await mountAt('/en/agency/properties')
    await vi.waitFor(() => wrapper.get('[data-testid="view-property"]'))
    await wrapper.get('[data-testid="view-property"]').trigger('click')
    // The first visit compiles the lazy page: slow when the whole suite runs at once.
    await vi.waitFor(() => wrapper.get('[data-testid="property-detail"]'), { timeout: 5000 })
    await settle()

    expect(router.currentRoute.value.name).toBe('agency.properties.view')
    const header = wrapper.get('[data-testid="property-detail-header"]')
    expect(header.text()).toContain('Villa Magnin')
    expect(header.text()).toContain('VF3W4-7VLKA-E')
    expect(header.text()).toContain('Fully rented')
    expect(header.text()).toContain('Angré Bessikoi, Cocody, Abidjan')
    expect(header.text()).toContain('3 BHK')
    expect(wrapper.get('[data-testid="property-active"]').text()).toBe('Active')
    expect(wrapper.get('[data-testid="property-map-link"]').attributes()).toMatchObject({
      href: 'https://www.google.com/maps/search/?api=1&query=5.36,-4.0083',
      rel: 'noopener noreferrer',
    })

    const owner = wrapper.get('[data-testid="property-owner-card"]')
    expect(owner.text()).toContain('Mory Diaby')
    expect(owner.text()).toContain('mory@example.com')
    expect(wrapper.get('[data-testid="property-manager"]').text()).toContain('Koffi Yao')
    expect(document.title).toBe('Property · MAAGI')
  })

  it('shows the landmark and a virtual tour link that opens in a new tab', async () => {
    signedIn({
      'GET /properties/property-1': ok({
        property: {
          ...PROPERTY,
          landmark: 'Behind the Cocody market',
          virtual_tour_url: 'https://tour.example.com/villa',
        },
      }),
    })
    const { wrapper } = await openDetail()
    expect(wrapper.get('[data-testid="property-landmark"]').text()).toBe('Behind the Cocody market')
    expect(wrapper.get('[data-testid="property-tour-link"]').attributes()).toMatchObject({
      href: 'https://tour.example.com/villa',
      target: '_blank',
      rel: 'noopener noreferrer',
    })
  })

  it('never makes a link of a tour address that is not https', async () => {
    signedIn({
      'GET /properties/property-1': ok({
        property: { ...PROPERTY, landmark: '  ', virtual_tour_url: 'javascript:alert(1)' },
      }),
    })
    const { wrapper } = await openDetail()
    expect(wrapper.find('[data-testid="property-tour-link"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="property-landmark"]').exists()).toBe(false)
    for (const bad of ['http://tour.example.com', 'data:text/html,x', 'ftp://x', 'tour', '']) {
      expect(safeExternalUrl(bad)).toBeNull()
    }
    expect(safeExternalUrl(' https://tour.example.com/a b ')).toBe('https://tour.example.com/a%20b')
  })

  it('shows the figures, characteristics, description and features it has', async () => {
    signedIn()
    const { wrapper } = await openDetail()

    // A single-unit property that is fully rented is fully occupied.
    expect(wrapper.get('[data-testid="kpi-occupancy"]').text()).toContain('100%')
    expect(wrapper.get('[data-testid="kpi-lastInspection"]').text()).toContain('Never')

    const stats = wrapper.get('[data-testid="property-stats"]').text()
    expect(stats).toContain('450')
    expect(stats).toContain('2000')
    expect(stats).toContain('Semi-furnished')

    const about = wrapper.get('[data-testid="property-about"]')
    expect(about.text()).toContain('Description')
    expect(about.text()).toContain('belle villa')
    expect(about.text()).not.toContain('About')
    // The text fits, so nothing to show more of.
    expect(about.find('[data-testid="property-about-toggle"]').exists()).toBe(false)

    const features = wrapper.get('[data-testid="property-features"]').text()
    expect(features).toContain('Pool')
    expect(features).toContain('Water')
    expect(features).toContain('rooftop')
    expect(features).not.toContain('Garden')
  })

  it('offers "Show more" when the description is cut off', async () => {
    // jsdom lays nothing out: make every paragraph taller than its box.
    const scroll = vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockReturnValue(200)
    const client = vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockReturnValue(80)
    try {
      signedIn()
      const { wrapper } = await openDetail()
      const toggle = wrapper.get('[data-testid="property-about-toggle"]')
      expect(toggle.text()).toBe('Show more')
      expect(toggle.attributes('aria-expanded')).toBe('false')
      expect(wrapper.get('#property-about-text').classes()).toContain('line-clamp-4')

      await toggle.trigger('click')
      expect(toggle.text()).toBe('Show less')
      expect(toggle.attributes('aria-expanded')).toBe('true')
      expect(wrapper.get('#property-about-text').classes()).not.toContain('line-clamp-4')
    } finally {
      scroll.mockRestore()
      client.mockRestore()
    }
  })

  it('offers the engagement types the property does not have', async () => {
    // A closed sales engagement does not count: sales can be offered again.
    const closedSales = { ...RENTAL, id: 'eng-2', engagement_type: 'sales', status: 'closed' }
    signedIn({ 'GET /properties/property-1/engagements': ok([RENTAL, closedSales]) })
    const { wrapper } = await openDetail()
    const banner = wrapper.get('[data-testid="engagement-banner"]').text()
    expect(banner).toContain('Sales')
    expect(banner).toContain('Tax')
    expect(banner).not.toContain('Rental')
  })

  it('lists the engagements and leases on the Rental tab, kept in the URL', async () => {
    const api = signedIn()
    const { wrapper } = await openDetail()
    await openTab(wrapper, 'rental')

    expect(router.currentRoute.value.query.tab).toBe('rental')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-row"]'))
    expect(wrapper.get('[data-testid="engagement-row"]').text()).toContain('Active')
    const lease = wrapper.get('[data-testid="lease-row"]').text()
    expect(lease).toContain('BAIL-0001')
    expect(lease).toContain('Aya Traoré')
    expect(api.find((call) => call.route === 'GET /leases')?.query).toMatchObject({
      property_id: 'property-1',
    })
  })

  it('shows a multi-unit property’s units and its occupancy', async () => {
    signedIn({
      'GET /properties/property-1': ok({
        property: { ...PROPERTY, is_multi_unit: true, total_units: 4 },
      }),
      'GET /properties/property-1/units': ok({ units: UNITS }),
    })
    const { wrapper } = await openDetail('/en/agency/properties/property-1?tab=units')

    await vi.waitFor(() => expect(wrapper.findAll('[data-testid="unit-row"]')).toHaveLength(4))
    expect(wrapper.get('[data-testid="unit-status-101"]').text()).toBe('Occupied')
    expect(wrapper.get('[data-testid="unit-status-103"]').text()).toBe('Available')

    await openTab(wrapper, 'overview')
    expect(wrapper.get('[data-testid="kpi-occupancy"]').text()).toContain('50%')
  })

  it('adds up maintenance and repair spending, leaving out voided expenses', async () => {
    const expense = (id: string, category: string, amount: number, status = 'paid') => ({
      id,
      category,
      description: id,
      total_amount: { amount, currency: 'XOF' },
      status,
      incurred_date: '2026-05-01',
    })
    signedIn({
      'GET /expenses': page([
        expense('e1', 'maintenance', 40_000),
        expense('e2', 'repair', 15_000),
        expense('e3', 'repair', 99_000, 'voided'),
        expense('e4', 'utilities', 7_000),
      ]),
    })
    const { wrapper } = await openDetail()
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="kpi-maintenance"]').text()).toMatch(/55[\s,.\u202f]000/),
    )
  })

  it('shows no maintenance figure to a user without financial access', async () => {
    const api = signedIn({}, ['properties:read'])
    const { wrapper } = await openDetail()
    expect(wrapper.get('[data-testid="kpi-maintenance"]').text()).toContain('—')
    expect(api.some((call) => call.route === 'GET /expenses')).toBe(false)
  })

  it('opens every photo from "View All"; there is no Images tab', async () => {
    signedIn()
    const { wrapper } = await openDetail()
    expect(wrapper.find('[data-testid="tab-images"]').exists()).toBe(false)

    await wrapper.get('[data-testid="gallery-view-all"]').trigger('click')
    await settle()
    const dialog = document.querySelector('[data-testid="property-photos"]')
    expect(dialog?.textContent).toContain('Photos of Villa Magnin')
    expect(dialog?.querySelectorAll('img')).toHaveLength(1)
    // One photo: no arrows to slide.
    expect(dialog?.querySelector('[data-testid="photo-next"]')).toBeNull()
  })

  it('slides through the photos one at a time from "View All"', async () => {
    signedIn({
      'GET /properties/property-1': ok({
        property: {
          ...PROPERTY,
          images: [
            { id: 'img-1', image_url: '/api/v1/files/f1/inline', is_primary: true, sort_order: 0 },
            { id: 'img-2', image_url: '/api/v1/files/f2/inline', is_primary: false, sort_order: 1 },
          ],
        },
      }),
      'GET /files/f2/inline': [200, 'image-2'],
    })
    const { wrapper } = await openDetail()
    await wrapper.get('[data-testid="gallery-view-all"]').trigger('click')
    await settle()

    const dialog = document.querySelector('[data-testid="property-photos"]')!
    expect(dialog.querySelectorAll('[data-testid="photo-slide"]')).toHaveLength(2)
    expect(dialog.querySelector('[data-testid="property-photos-position"]')?.textContent).toContain(
      'Photo 1 of 2',
    )
    expect(dialog.querySelector('[data-testid="photo-previous"]')?.textContent).toContain(
      'Previous photo',
    )
    expect(dialog.querySelector('[data-testid="photo-next"]')?.textContent).toContain('Next photo')
    expect(dialog.querySelector('[data-slot="dialog-footer"]')?.textContent).toContain(
      'Manage photos',
    )
  })

  it('shows the full photo small when the thumbnail is the storage server address', async () => {
    const thumb = 'http://garage:3902/maagi-storage/tenants//general/thumb_1.jpg'
    const api = signedIn({
      'GET /properties/property-1': ok({
        property: {
          ...PROPERTY,
          images: [
            {
              id: 'img-1',
              image_url: '/api/v1/files/f1/inline',
              thumbnail_url: thumb,
              is_primary: true,
              sort_order: 0,
            },
          ],
        },
      }),
    })
    const { wrapper } = await openDetail()

    const sources = wrapper
      .get('[data-testid="property-gallery"]')
      .findAll('img')
      .map((img) => img.attributes('src'))
    expect(sources.length).toBeGreaterThan(1)
    expect(sources).not.toContain(thumb)
    expect(sources.every((src) => src === 'blob:photo')).toBe(true)
    expect(api.filter((call) => call.route === 'GET /files/f1/inline')).not.toHaveLength(0)
  })

  it('shows each property cover photo on the list', async () => {
    // jsdom has no IntersectionObserver: report every row as on screen at once.
    vi.stubGlobal(
      'IntersectionObserver',
      class {
        constructor(private readonly callback: IntersectionObserverCallback) {}
        observe(target: Element) {
          this.callback(
            [{ isIntersecting: true, target } as IntersectionObserverEntry],
            this as unknown as IntersectionObserver,
          )
        }
        unobserve() {}
        disconnect() {}
      },
    )
    signedIn()
    const { wrapper } = await mountAt('/en/agency/properties')
    await vi.waitFor(() => wrapper.get('[data-testid="property-cover"] img'))
    expect(wrapper.get('[data-testid="property-cover"] img').attributes('src')).toBe('blob:photo')
  })

  it('says when the property does not exist', async () => {
    signedIn({ 'GET /properties/missing': fail(404, 'not_found') })
    const { wrapper } = await mountAt('/en/agency/properties/missing')
    await vi.waitFor(() => wrapper.get('[data-testid="property-detail-error"]'))
    expect(wrapper.text()).toContain('This property does not exist')
  })

  it('renders in French', async () => {
    signedIn()
    const { wrapper } = await openDetail('/fr/agency/properties/property-1')
    expect(wrapper.get('[data-testid="tab-overview"]').text()).toBe('Aperçu')
    expect(wrapper.get('[data-testid="property-features"]').text()).toContain('Piscine')
    expect(wrapper.get('[data-testid="property-detail-header"]').text()).toContain(
      'Entièrement loué',
    )
  })
})

describe('property detail access', () => {
  it('shows editing, uploads and expenses to a user allowed them', async () => {
    signedIn()
    const { wrapper } = await openDetail('/en/agency/properties/property-1?tab=documents')
    expect(wrapper.find('[data-testid="property-detail-edit"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="tab-expenses"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="document-upload"]').exists()).toBe(true)
  })

  it('hides them from a user who can only read properties', async () => {
    signedIn({}, ['properties:read'])
    const { wrapper } = await openDetail('/en/agency/properties/property-1?tab=documents')
    expect(wrapper.find('[data-testid="property-detail-edit"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="tab-expenses"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="document-upload"]').exists()).toBe(false)
    // The documents are still listed.
    expect(wrapper.get('[data-testid="property-document"]').text()).toContain('Titre foncier 2023')
  })
})

describe('property documents', () => {
  const el = <T extends Element = HTMLElement>(selector: string) => {
    const found = document.querySelector<T>(selector)
    if (!found) throw new Error(`Nothing matches ${selector}`)
    return found
  }

  async function openUpload(wrapper: VueWrapper) {
    await wrapper.get('[data-testid="document-upload"]').trigger('click')
    await settle()
    el('[data-testid="document-upload-dialog"]')
  }

  async function submitUpload() {
    el('#document-upload-form').dispatchEvent(
      new Event('submit', { cancelable: true, bubbles: true }),
    )
    await settle()
  }

  it('lists the documents with their type, size and verification', async () => {
    signedIn()
    const { wrapper } = await openDetail('/en/agency/properties/property-1?tab=documents')
    const row = wrapper.get('[data-testid="property-document"]').text()
    expect(row).toContain('Titre foncier 2023')
    expect(row).toContain('Title deed')
    expect(row).toContain('2 kB')
    expect(row).toContain('Verified')
  })

  it('asks for a file and a type before uploading', async () => {
    const api = signedIn()
    const { wrapper } = await openDetail('/en/agency/properties/property-1?tab=documents')
    await openUpload(wrapper)
    await submitUpload()

    const dialog = el('[data-testid="document-upload-dialog"]').textContent
    expect(dialog).toContain('Choose a file.')
    expect(dialog).toContain('Choose a document type.')
    expect(api.some((call) => call.route === 'POST /properties/property-1/documents')).toBe(false)
  })

  it('uploads a document, then shows it with a confirmation', async () => {
    let uploaded = false
    const NEW_DOC = {
      id: 'doc-2',
      document_type: 'building_permit',
      title: 'Permis 2024',
      file_name: 'permis.pdf',
      file_url: '/api/v1/files/d2/inline',
    }
    const api = signedIn({
      'POST /properties/property-1/documents': () => {
        uploaded = true
        return [201, { success: true, data: { document_id: 'doc-2' } }]
      },
      'GET /properties/property-1': () =>
        ok({
          property: uploaded
            ? { ...PROPERTY, documents: [...PROPERTY.documents!, NEW_DOC] }
            : PROPERTY,
        }),
    })
    const { wrapper } = await openDetail('/en/agency/properties/property-1?tab=documents')
    await openUpload(wrapper)

    const input = el<HTMLInputElement>('[data-testid="document-file"]')
    const file = new File(['%PDF'], 'permis.pdf', { type: 'application/pdf' })
    Object.defineProperty(input, 'files', { value: [file], configurable: true })
    input.dispatchEvent(new Event('change', { bubbles: true }))
    el('[data-testid="document-type"]').dispatchEvent(
      new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }),
    )
    await settle()
    el('[data-testid="document-type-building_permit"]').dispatchEvent(
      new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }),
    )
    await settle()
    const title = el<HTMLInputElement>('[data-testid="document-title"]')
    title.value = 'Permis 2024'
    title.dispatchEvent(new Event('input', { bubbles: true }))
    await submitUpload()

    const call = api.find((c) => c.route === 'POST /properties/property-1/documents')
    expect(call?.body).toBeInstanceOf(FormData)
    const form = call!.body as FormData
    expect(form.get('document')).toBe(file)
    expect(form.get('document_type')).toBe('building_permit')
    expect(form.get('title')).toBe('Permis 2024')

    await vi.waitFor(() =>
      expect(wrapper.findAll('[data-testid="property-document"]')).toHaveLength(2),
    )
    expect(wrapper.get('[data-testid="document-uploaded"]').text()).toContain(
      'Permis 2024 was uploaded.',
    )
  })

  it('explains a refused upload in the user’s words', async () => {
    signedIn({ 'POST /properties/property-1/documents': fail(403, 'forbidden') })
    const { wrapper } = await openDetail('/en/agency/properties/property-1?tab=documents')
    await openUpload(wrapper)

    const input = el<HTMLInputElement>('[data-testid="document-file"]')
    Object.defineProperty(input, 'files', {
      value: [new File(['x'], 'scan.jpg', { type: 'image/jpeg' })],
      configurable: true,
    })
    input.dispatchEvent(new Event('change', { bubbles: true }))
    el('[data-testid="document-type"]').dispatchEvent(
      new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }),
    )
    await settle()
    el('[data-testid="document-type-other"]').dispatchEvent(
      new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }),
    )
    await settle()
    await submitUpload()

    await vi.waitFor(() =>
      expect(el('[data-testid="document-upload-dialog"]').textContent).toContain(
        'You are not allowed to add documents to this property.',
      ),
    )
  })
})

describe('occupancy card', () => {
  const stats = (extra: Record<string, unknown> = {}) =>
    ok({
      property_id: 'property-1',
      total_units: 4,
      available_units: 1,
      rented_units: 3,
      owner_occupied_units: 0,
      maintenance_units: 0,
      renovation_units: 0,
      reserved_units: 0,
      inactive_units: 0,
      occupancy_rate: 75,
      ...extra,
    })
  const occupancy = (wrapper: VueWrapper) => wrapper.get('[data-testid="kpi-occupancy"]')

  it('asks the API for the property’s unit statistics and shows its figure', async () => {
    const api = signedIn({ 'GET /properties/property-1/units/stats': stats() })
    const { wrapper } = await openDetail()
    await vi.waitFor(() => expect(occupancy(wrapper).text()).toContain('75%'))
    expect(occupancy(wrapper).get('[data-testid="kpi-occupancy-hint"]').text()).toBe(
      '3 of 4 units let',
    )
    expect(api.filter((c) => c.route === 'GET /properties/property-1/units/stats')).toHaveLength(1)
  })

  it('falls back on the property status when the statistics fail, without an error banner', async () => {
    signedIn({
      'GET /properties/property-1/units/stats': fail(500, 'server_error'),
      'GET /properties/property-1': ok({
        property: { ...PROPERTY, property_status: 'fully_rented' },
      }),
    })
    const { wrapper } = await openDetail()
    await vi.waitFor(() => expect(occupancy(wrapper).text()).toContain('100%'), { timeout: 8000 })
    expect(occupancy(wrapper).find('[data-testid="kpi-occupancy-hint"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="property-error"]').exists()).toBe(false)
  })

  it('falls back quietly when the user may not read the statistics (403)', async () => {
    signedIn({ 'GET /properties/property-1/units/stats': fail(403, 'forbidden') })
    const { wrapper } = await openDetail()
    await vi.waitFor(() => expect(occupancy(wrapper).text()).toMatch(/\d+%/))
    expect(wrapper.find('[data-testid="property-detail"]').exists()).toBe(true)
  })

  it('ignores an answer it cannot trust', async () => {
    signedIn({
      'GET /properties/property-1/units/stats': stats({ total_units: -3, rented_units: 'many' }),
      'GET /properties/property-1': ok({
        property: { ...PROPERTY, property_status: 'fully_rented' },
      }),
    })
    const { wrapper } = await openDetail()
    await vi.waitFor(() => expect(occupancy(wrapper).text()).toContain('100%'))
  })

  it('shows a dash and “No unit to let” when every unit is lived in by the owner', async () => {
    signedIn({
      'GET /properties/property-1/units/stats': stats({
        total_units: 2,
        rented_units: 0,
        available_units: 0,
        owner_occupied_units: 2,
        occupancy_rate: 0,
      }),
    })
    const { wrapper } = await openDetail()
    await vi.waitFor(() =>
      expect(occupancy(wrapper).get('[data-testid="kpi-occupancy-hint"]').text()).toBe(
        'No unit to let',
      ),
    )
    expect(occupancy(wrapper).text()).toContain('—')
  })

  it('says the figure in French', async () => {
    signedIn({ 'GET /properties/property-1/units/stats': stats() })
    const { wrapper } = await openDetail('/fr/agency/properties/property-1')
    await vi.waitFor(() =>
      expect(occupancy(wrapper).get('[data-testid="kpi-occupancy-hint"]').text()).toBe(
        '3 lots loués sur 4',
      ),
    )
  })
})

describe('rental tab renters', () => {
  it('shows the renter name the leases list sends, when there is no renter object', async () => {
    signedIn({
      'GET /leases': page([
        {
          ...LEASE,
          id: 'lease-9',
          lease_number: 'BAIL-0009',
          renter: null,
          renter_name: 'Aya Traoré',
        },
      ]),
    })
    const { wrapper } = await openDetail('/en/agency/properties/property-1?tab=rental')
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="lease-row"]').text()).toContain('Aya Traoré'),
    )
  })
})

describe('units table', () => {
  const MULTI = { ...PROPERTY, is_multi_unit: true, total_units: 4 }

  async function openUnits(extra: Handlers = {}, permissions = ['*:*']) {
    const api = signedIn(
      {
        'GET /properties/property-1': ok({ property: MULTI }),
        'GET /properties/property-1/units': ok({ units: UNITS }),
        ...extra,
      },
      permissions,
    )
    const { wrapper } = await openDetail('/en/agency/properties/property-1?tab=units')
    await vi.waitFor(() => expect(wrapper.findAll('[data-testid="unit-row"]')).toHaveLength(4))
    await settle()
    return { api, wrapper }
  }

  const rows = (wrapper: VueWrapper) => wrapper.findAll('[data-testid="unit-row"]')
  const selectedCount = (wrapper: VueWrapper) =>
    wrapper.get('[data-testid="units-selected"]').text()

  it('shows each unit with its tenant, rent and lease dates', async () => {
    const { wrapper } = await openUnits()
    const row = rows(wrapper)[1]!.text()
    expect(row).toContain('102')
    expect(row).toContain('AT')
    expect(row).toContain('Aya Traoré')
    expect(row).toContain('250,000')
    expect(row).toContain('Dec 20, 2025')
    expect(row).toContain('Jan 1, 2026')
    expect(row).toContain('Dec 31, 2026')
    // Nothing owed is shown as zero, not as a dash.
    expect(wrapper.get('[data-testid="unit-due-102"]').text()).toContain('0')
    expect(wrapper.get('[data-testid="unit-due-101"]').text()).toBe('—')
  })

  it('selects rows by click, a range with Shift+Click, all, or none', async () => {
    const { wrapper } = await openUnits()
    expect(selectedCount(wrapper)).toBe('0 Selected')

    await rows(wrapper)[0]!.trigger('click')
    await rows(wrapper)[2]!.trigger('click', { shiftKey: true })
    expect(selectedCount(wrapper)).toBe('3 Selected')
    expect(rows(wrapper)[1]!.attributes('data-state')).toBe('selected')
    expect(rows(wrapper)[3]!.attributes('data-state')).toBeUndefined()

    await rows(wrapper)[0]!.trigger('click')
    expect(selectedCount(wrapper)).toBe('2 Selected')

    await wrapper.get('[data-testid="units-select-all"]').trigger('click')
    expect(selectedCount(wrapper)).toBe('4 Selected')
    await wrapper.get('[data-testid="units-clear"]').trigger('click')
    expect(selectedCount(wrapper)).toBe('0 Selected')
  })

  it('archives the selected units, keeping the rented ones', async () => {
    const { api, wrapper } = await openUnits({
      'PATCH /units/u3/status': ok({}),
      'PATCH /units/u4/status': ok({}),
    })
    await wrapper.get('[data-testid="units-select-all"]').trigger('click')
    await wrapper.get('[data-testid="units-archive"]').trigger('click')
    await vi.waitFor(() => wrapper.get('[data-testid="units-notice"]'))

    const patched = api.filter((call) => call.route.startsWith('PATCH /units/'))
    expect(patched.map((call) => call.route).sort()).toEqual([
      'PATCH /units/u3/status',
      'PATCH /units/u4/status',
    ])
    expect(patched[0]!.body).toEqual({ status: 'inactive' })
    const notice = wrapper.get('[data-testid="units-notice"]').text()
    expect(notice).toContain('2 units archived.')
    expect(notice).toContain('2 rented units were kept.')
  })

  it('deletes the selected units once confirmed', async () => {
    const { api, wrapper } = await openUnits({ 'DELETE /units/u4': ok(null) })
    await rows(wrapper)[3]!.trigger('click')
    await wrapper.get('[data-testid="units-delete"]').trigger('click')
    await settle()
    expect(api.some((call) => call.route.startsWith('DELETE'))).toBe(false)

    const confirm = document.querySelector<HTMLButtonElement>(
      '[data-testid="units-delete-confirm"]',
    )!
    expect(confirm.textContent).toContain('Delete 1 unit')
    confirm.click()
    await vi.waitFor(() => wrapper.get('[data-testid="units-notice"]'))
    expect(api.filter((call) => call.route === 'DELETE /units/u4')).toHaveLength(1)
    expect(wrapper.get('[data-testid="units-notice"]').text()).toContain('1 unit deleted.')
  })

  it('sorts by tenant, units without one last', async () => {
    const { wrapper } = await openUnits()
    await wrapper.get('[data-testid="units-sort-tenant"]').trigger('click')
    expect(rows(wrapper)[0]!.text()).toContain('102')
    const header = wrapper.get('[data-testid="units-sort-tenant"]').element.closest('th')!
    expect(header.getAttribute('aria-sort')).toBe('ascending')
  })

  it('offers no selection or actions to a user who can only read', async () => {
    const { wrapper } = await openUnits({}, ['properties:read'])
    expect(wrapper.find('[data-testid="units-selected"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="unit-actions-101"]').exists()).toBe(false)
    await rows(wrapper)[0]!.trigger('click')
    expect(rows(wrapper)[0]!.attributes('data-state')).toBeUndefined()
  })
})

describe('publishing a draft from the detail page', () => {
  const DRAFT = { ...PROPERTY, property_status: 'draft' }

  it('publishes a draft for a user allowed to approve', async () => {
    let current: ApiProperty = DRAFT
    const api = signedIn({
      'GET /properties/property-1': () => ok({ property: current }),
      'PATCH /properties/property-1/status': () => {
        current = { ...DRAFT, property_status: 'available' }
        return ok({ property: current })
      },
    })
    const { wrapper } = await openDetail()
    expect(wrapper.find('[data-testid="property-active"]').exists()).toBe(false)

    await wrapper.get('[data-testid="property-detail-publish"]').trigger('click')
    await vi.waitFor(() =>
      expect(wrapper.find('[data-testid="property-detail-publish"]').exists()).toBe(false),
    )
    expect(api.find((call) => call.route === 'PATCH /properties/property-1/status')?.body).toEqual({
      status: 'available',
      reason: 'Published',
    })
    expect(wrapper.get('[data-testid="property-active"]').text()).toBe('Active')
  })

  it('says when publishing is refused', async () => {
    signedIn({
      'GET /properties/property-1': ok({ property: DRAFT }),
      'PATCH /properties/property-1/status': fail(403, 'forbidden'),
    })
    const { wrapper } = await openDetail()
    await wrapper.get('[data-testid="property-detail-publish"]').trigger('click')
    await vi.waitFor(() => wrapper.get('[data-testid="property-publish-error"]'))
    expect(wrapper.get('[data-testid="property-publish-error"]').text()).toContain(
      'You are not allowed to publish this property.',
    )
  })

  it('offers no Publish without properties:approve', async () => {
    signedIn({ 'GET /properties/property-1': ok({ property: DRAFT }) }, [
      'properties:read',
      'properties:update',
    ])
    const { wrapper } = await openDetail()
    expect(wrapper.find('[data-testid="property-detail-edit"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="property-detail-publish"]').exists()).toBe(false)
  })

  it('offers no Publish for a published property', async () => {
    signedIn()
    const { wrapper } = await openDetail()
    expect(wrapper.find('[data-testid="property-detail-publish"]').exists()).toBe(false)
  })
})
