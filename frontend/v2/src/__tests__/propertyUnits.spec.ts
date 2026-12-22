import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, type VueWrapper } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import type { ApiOwner } from '../features/owners/types'
import {
  emptyRow,
  rowChanges,
  rowToPayload,
  validateUnits,
} from '../features/properties/create/units'
import type { ApiProperty, ApiUnit } from '../features/properties/types'
import { applyBrand } from '../lib/brand'
import {
  authResponse,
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
  status: 'active',
  verification_status: 'verified',
  id_verification_status: 'verified',
  properties_count: 1,
}

const BUILDING: ApiProperty = {
  id: 'property-9',
  title: 'Résidence Test',
  property_type: 'building',
  property_status: 'available',
  address: { street: 'Rue des Jardins', city: 'Abidjan', country: 'CI' },
  neighborhood: 'Cocody',
  city: 'Abidjan',
  country: 'CI',
  characteristics: { total_area: 420, bedrooms: 0, bathrooms: 0 },
  owner_id: 'owner-1',
  is_multi_unit: true,
}

const unit = (n: number, extra: Partial<ApiUnit> = {}): ApiUnit => ({
  id: `u${n}`,
  unit_number: String(n),
  unit_type: 'apartment',
  bedrooms: 2,
  bathrooms: 1,
  status: 'available',
  market_rent: { amount: 150_000, currency: 'XOF' },
  ...extra,
})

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

/** The bulk endpoint: creates every unit it is given unless `reject` names its number. */
const bulk =
  (reject: string[] = []) =>
  (body: unknown): [number, unknown] => {
    const units = (body as { units: { unit_number: string }[] }).units
    const failed = units
      .map((item, index) => ({ index, unit_number: item.unit_number }))
      .filter((item) => reject.includes(item.unit_number))
      .map((item) => ({ ...item, error: 'unit with this number already exists for this property' }))
    const created = units
      .filter((item) => !reject.includes(item.unit_number))
      .map((item) => ({ ...item, id: `new-${item.unit_number}`, status: 'available' }))
    return [
      failed.length ? 207 : 201,
      {
        success: true,
        message: 'OK',
        data: {
          created,
          failed,
          total_count: units.length,
          success_count: created.length,
          failed_count: failed.length,
        },
      },
    ]
  }

type Handlers = Parameters<typeof mockApi>[0]

function signedIn(extra: Handlers = {}) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored-refresh')
  const role = {
    name: 'Agency Administrator',
    slug: 'agency_admin',
    ui_profile: 'agency_dashboard',
    permissions: [{ slug: '*:*' }],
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
    'GET /owners/owner-1': ok(OWNER),
    'GET /properties': page<ApiProperty>([]),
    ...extra,
  })
}

const calls = (all: ReturnType<typeof mockApi>, route: string) =>
  all.filter((call) => call.route === route)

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

async function choose(wrapper: VueWrapper, trigger: string, item: string) {
  await wrapper.get(`[data-testid="${trigger}"]`).trigger('keydown', { key: 'Enter' })
  await flushPromises()
  document
    .querySelector(`[data-testid="${item}"]`)!
    .dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
  await settle()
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

/** A new building, through the description, owner and features steps, to the units. */
async function toUnitsStep(wrapper: VueWrapper) {
  await choose(wrapper, 'property-type', 'property-type-building')
  await type(wrapper, 'input[name="title"]', 'Résidence Test')
  await type(wrapper, 'input[name="total_area"]', '420')
  await type(wrapper, 'input[name="street"]', 'Rue des Jardins')
  await type(wrapper, 'input[name="city"]', 'Abidjan')
  await next(wrapper)
  await vi.waitFor(() => wrapper.get('[data-testid="owner-option-owner-1"]'))
  await wrapper.get('[data-testid="owner-option-owner-1"]').trigger('click')
  await settle()
  await next(wrapper)
  await next(wrapper)
  expect(currentStep(wrapper)).toBe('step-units')
}

async function confirmAndSubmit(wrapper: VueWrapper) {
  if (currentStep(wrapper) !== 'step-review') await next(wrapper)
  const box = wrapper.get('[data-testid="confirm-accurate"]')
  if (box.attributes('data-state') !== 'checked') {
    await box.trigger('click')
    await settle()
  }
  await next(wrapper)
}

describe('units', () => {
  it('flags missing and repeated numbers and rents with too many decimals', () => {
    const rows = [
      emptyRow({ unit_number: '1' }),
      emptyRow({ unit_number: ' 1 ' }),
      emptyRow({ unit_number: '' }),
      emptyRow({ unit_number: '4', rent: '1500.50' }),
      emptyRow({ unit_number: '5', bedrooms: 'two' }),
    ]
    const errors = validateUnits(rows, 'XOF')
    expect(errors[rows[0]!.key]).toEqual({ unit_number: 'properties.units.validation.duplicate' })
    expect(errors[rows[1]!.key]).toEqual({ unit_number: 'properties.units.validation.duplicate' })
    expect(errors[rows[2]!.key]).toEqual({
      unit_number: 'properties.units.validation.numberRequired',
    })
    expect(errors[rows[3]!.key]).toEqual({ rent: 'properties.units.validation.rent' })
    expect(errors[rows[4]!.key]).toEqual({ bedrooms: 'properties.units.validation.wholeNumber' })
    // In euros, cents are fine.
    expect(validateUnits([emptyRow({ unit_number: '1', rent: '1250,50' })], 'EUR')).toEqual({})
  })

  it('sends money in minor units and only the fields that are set', () => {
    expect(
      rowToPayload(emptyRow({ unit_number: ' 12 ', floor: '1', rent: '150 000' }), 'XOF'),
    ).toEqual({
      unit_number: '12',
      unit_type: 'apartment',
      floor_number: 1,
      bedrooms: 0,
      bathrooms: 0,
      market_rent: { amount: 150_000, currency: 'XOF' },
    })
    expect(rowToPayload(emptyRow({ unit_number: '1', rent: '1250,5' }), 'EUR').market_rent).toEqual(
      {
        amount: 125_050,
        currency: 'EUR',
      },
    )
    const row = emptyRow({ unit_number: '1', rent: '100' })
    expect(rowChanges({ ...row }, row, 'XOF')).toBeNull()
    expect(rowChanges({ ...row, rent: '120' }, row, 'XOF')).toMatchObject({
      market_rent: { amount: 120, currency: 'XOF' },
    })
  })
})

describe('units in the property form', () => {
  it('skips the units step for a single-unit property', async () => {
    signedIn()
    const { wrapper } = await mountAt('/en/agency/properties/new')

    expect(wrapper.find('[data-testid="step-units"]').exists()).toBe(false)
    await choose(wrapper, 'property-type', 'property-type-building')
    expect(wrapper.find('[data-testid="step-units"]').exists()).toBe(true)
  })

  it('adds units one by one, then creates them in one request after the property', async () => {
    const all = signedIn({
      'POST /properties': ok({ property: BUILDING }),
      'POST /properties/property-9/units/bulk': bulk(),
    })
    const { wrapper } = await mountAt('/en/agency/properties/new')
    await toUnitsStep(wrapper)

    expect(wrapper.find('[data-testid="unit-generator"]').exists()).toBe(false)
    for (let i = 0; i < 4; i++) {
      await wrapper.get('[data-testid="unit-add"]').trigger('click')
      await settle()
    }
    for (const [i, number] of ['101', '102', '201', '202'].entries()) {
      await wrapper.get(`[data-testid="unit-unit_number-${i}"]`).setValue(number)
      await wrapper.get(`[data-testid="unit-floor-${i}"]`).setValue(number.slice(0, 1))
      await wrapper.get(`[data-testid="unit-rent-${i}"]`).setValue('150000')
    }
    await settle()

    expect(wrapper.get('[data-testid="unit-summary"]').text()).toContain('4 units')
    expect(wrapper.get('[data-testid="unit-summary"]').text()).toContain('600')

    await next(wrapper)
    expect(currentStep(wrapper)).toBe('step-review')
    expect(wrapper.get('[data-testid="review-units"]').text()).toContain('4 units')
    await confirmAndSubmit(wrapper)

    expect(calls(all, 'POST /properties')).toHaveLength(1)
    expect(lastCall(calls(all, 'POST /properties'))?.body).toMatchObject({ is_multi_unit: true })
    const sent = (
      lastCall(calls(all, 'POST /properties/property-9/units/bulk'))?.body as
        { units: unknown[] } | undefined
    )?.units
    expect(sent).toHaveLength(4)
    expect(sent?.[0]).toEqual({
      unit_number: '101',
      unit_type: 'apartment',
      floor_number: 1,
      bedrooms: 0,
      bathrooms: 0,
      market_rent: { amount: 150_000, currency: 'XOF' },
    })
    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('agency.properties'))
  })

  it('holds the units step until every row is right', async () => {
    signedIn()
    const { wrapper } = await mountAt('/en/agency/properties/new')
    await toUnitsStep(wrapper)

    await wrapper.get('[data-testid="unit-add"]').trigger('click')
    await wrapper.get('[data-testid="unit-add"]').trigger('click')
    await settle()
    await wrapper.get('[data-testid="unit-unit_number-1"]').setValue('1')
    await next(wrapper)

    expect(currentStep(wrapper)).toBe('step-units')
    expect(wrapper.get('[data-testid="property-form-error"]').text()).toContain(
      'Some units need fixing',
    )
    expect(wrapper.text()).toContain('This number is used twice.')
  })

  it('keeps the property when some units fail, and retries only those', async () => {
    let reject = ['2']
    const all = signedIn({
      'POST /properties': ok({ property: BUILDING }),
      'PUT /properties/property-9': ok({ property: BUILDING }),
      'POST /properties/property-9/units/bulk': (body) => bulk(reject)(body),
    })
    const { wrapper } = await mountAt('/en/agency/properties/new')
    await toUnitsStep(wrapper)
    for (let i = 0; i < 3; i++) await wrapper.get('[data-testid="unit-add"]').trigger('click')
    await settle()
    await confirmAndSubmit(wrapper)

    // The property exists; the form stays on the units with the failed one marked.
    await vi.waitFor(() => expect(currentStep(wrapper)).toBe('step-units'))
    expect(wrapper.get('[data-testid="property-form-error"]').text()).toContain(
      'Résidence Test was created, but some units could not be saved (1)',
    )
    expect(wrapper.get('[data-testid="unit-error-1"]').text()).toContain('already exists')
    expect(router.currentRoute.value.name).toBe('agency.properties.new')

    reject = []
    await wrapper.get('[data-testid="unit-unit_number-1"]').setValue('2b')
    await settle()
    await confirmAndSubmit(wrapper)

    // Saved again as an update, with only the unit that failed.
    expect(calls(all, 'POST /properties')).toHaveLength(1)
    expect(calls(all, 'PUT /properties/property-9')).toHaveLength(1)
    const retried = lastCall(calls(all, 'POST /properties/property-9/units/bulk'))?.body as {
      units: { unit_number: string }[]
    }
    expect(retried.units.map((item) => item.unit_number)).toEqual(['2b'])
    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('agency.properties'))
    await flushPromises()
    expect(wrapper.get('[data-testid="property-notice"]').text()).toContain(
      'Résidence Test was created.',
    )
  })

  it('edits, removes and adds units of a saved property', async () => {
    const all = signedIn({
      'GET /properties/property-9': ok({ property: BUILDING }),
      'GET /properties/property-9/units': ok({ units: [unit(1), unit(2)] }),
      'PUT /properties/property-9': ok({ property: BUILDING }),
      'PUT /units/u1': ok(unit(1)),
      'DELETE /units/u2': ok(null),
      'POST /properties/property-9/units/bulk': bulk(),
    })
    const { wrapper } = await mountAt('/en/agency/properties/property-9/edit')
    await vi.waitFor(() => wrapper.get('[data-testid="property-form"]'))

    await next(wrapper)
    await next(wrapper)
    await next(wrapper)
    expect(currentStep(wrapper)).toBe('step-units')
    expect(wrapper.get<HTMLInputElement>('[data-testid="unit-rent-0"]').element.value).toBe(
      '150000',
    )

    await wrapper.get('[data-testid="unit-rent-0"]').setValue('175000')
    await wrapper.get('[data-testid="unit-remove-1"]').trigger('click')
    await wrapper.get('[data-testid="unit-add"]').trigger('click')
    await settle()
    await confirmAndSubmit(wrapper)

    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('agency.properties'))
    expect(lastCall(calls(all, 'PUT /units/u1'))?.body).toMatchObject({
      market_rent: { amount: 175_000, currency: 'XOF' },
    })
    expect(calls(all, 'DELETE /units/u2')).toHaveLength(1)
    const added = lastCall(calls(all, 'POST /properties/property-9/units/bulk'))?.body as {
      units: { unit_number: string }[]
    }
    expect(added.units.map((item) => item.unit_number)).toEqual(['2'])
  })
})
