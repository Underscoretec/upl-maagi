/**
 * PropertyForm — country-adaptive Location section (Phase M3).
 *
 * Validates the schema-driven rewire of the Location block:
 *
 *  1. When the tenant's country pack contributes no `property_address`
 *     schema (empty=true), PropertyForm falls back to the legacy
 *     hardcoded 4-field layout (address / city / region / postalCode).
 *
 *  2. When the pack contributes a non-empty schema (e.g. the CI 8-field
 *     shape), PropertyForm iterates the resolved schema — the legacy
 *     Address/City/Region/PostalCode inputs are gone; the pack-declared
 *     keys (commune, lot, ilot, parcelle, landmark, city, country)
 *     render in their place.
 *
 *  3. Consecutive fields sharing the same `groupKey` cluster inside one
 *     fieldset (Ivorian cadastral trio: lot / ilot / parcelle).
 *
 * Confirms Foundational invariant #4 from
 * docs/proposals/customizations/01-framework-proposal.md — modules
 * render forms by iterating over the resolved schema.
 */

import { describe, it, expect, vi, beforeEach } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { createTestingPinia } from '@pinia/testing'

import PropertyForm from '../PropertyForm.vue'
import type { UISchema } from '@/services/customizationsApi'

// ─── Fixtures ────────────────────────────────────────────────────────────────

const EMPTY_SCHEMA: UISchema = {
  name: 'property_address',
  fields: [],
  empty: true,
}

// Mirrors what the CI pack serves after the M1 seed + label-key rename
// + cadastral group_key migrations + field-key rename to Property vocab.
// Canonical keys (address, municipality, lot_number, block, parcel) match
// the Property struct; `landmark` is intentionally novel — it falls
// through to Property.LocationData JSONB bag.
const CI_SCHEMA: UISchema = {
  name: 'property_address',
  empty: false,
  fields: [
    { key: 'address', input: 'text', required: false, labelKey: 'country_forms.address.street' },
    {
      key: 'landmark',
      input: 'text',
      required: false,
      labelKey: 'country_forms.address.landmark_ci',
      hintKey: 'country_forms.address.landmark_ci_hint',
    },
    { key: 'municipality', input: 'text', required: true, labelKey: 'country_forms.address.commune_ci' },
    {
      key: 'lot_number',
      input: 'text',
      required: false,
      labelKey: 'country_forms.address.lot_ci',
      groupKey: 'country_forms.address.groups.cadastral_ci',
    },
    {
      key: 'block',
      input: 'text',
      required: false,
      labelKey: 'country_forms.address.ilot_ci',
      groupKey: 'country_forms.address.groups.cadastral_ci',
    },
    {
      key: 'parcel',
      input: 'text',
      required: false,
      labelKey: 'country_forms.address.parcelle_ci',
      groupKey: 'country_forms.address.groups.cadastral_ci',
    },
    { key: 'city', input: 'text', required: true, labelKey: 'country_forms.address.city' },
    {
      key: 'country',
      input: 'readonly_country',
      required: true,
      labelKey: 'country_forms.address.country',
      value: 'CI',
    },
  ],
}

// ─── Mocks ───────────────────────────────────────────────────────────────────

const getUISchemaMock = vi.fn()

vi.mock('@/services/customizationsApi', async () => {
  const actual = await vi.importActual<typeof import('@/services/customizationsApi')>(
    '@/services/customizationsApi'
  )
  return {
    ...actual,
    customizationsApi: {
      getUISchema: (name: string) => getUISchemaMock(name),
    },
  }
})

// Owner store is exercised by PropertyForm on mount; short-circuit it.
vi.mock('@/stores/owner', () => ({
  useOwnerStore: () => ({
    activeOwners: [],
    fetchOwners: vi.fn(async () => {}),
  }),
}))

// Property store — only accessed for its `error` reactive prop.
vi.mock('@/stores/property', () => ({
  usePropertyStore: () => ({ error: null }),
}))

// ─── Helpers ─────────────────────────────────────────────────────────────────

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  fallbackLocale: 'en',
  messages: {
    en: {
      common: { loading: 'Loading', error: 'Error' },
      property: {
        location: 'Location',
        address: 'Address',
        addressPlaceholder: 'Address',
        city: 'City',
        cityPlaceholder: 'City',
        region: 'Region',
        regionPlaceholder: 'Region',
        postalCode: 'Postal Code',
        postalCodePlaceholder: 'Postal Code',
        details: 'Details',
        bedrooms: 'Bedrooms',
        bathrooms: 'Bathrooms',
        area: 'Area',
        yearBuilt: 'Year Built',
        characteristics: 'Characteristics',
        createProperty: 'Create',
        updateProperty: 'Update',
        creating: 'Creating',
        updating: 'Updating',
      },
      country_forms: {
        address: {
          street: 'Street',
          city: 'City',
          country: 'Country',
          commune_ci: 'Commune',
          landmark_ci: 'Landmark',
          landmark_ci_hint: 'e.g. across from the pharmacy',
          lot_ci: 'Lot #',
          ilot_ci: 'Block (Îlot)',
          parcelle_ci: 'Parcel #',
          groups: { cadastral_ci: 'Cadastral information' },
        },
      },
    },
  },
})

async function mountForm(): Promise<VueWrapper> {
  const wrapper = mount(PropertyForm, {
    props: { mode: 'create' },
    global: {
      plugins: [i18n, createTestingPinia({ createSpy: vi.fn })],
      stubs: {
        // The owner-creation modal + heroicons carry no relevance here.
        OwnerCreateModal: true,
        ExclamationTriangleIcon: true,
        UsersIcon: true,
        PlusIcon: true,
      },
    },
  })
  // Let onMounted → schema fetch → addressSchemaLoading=false + re-render.
  await flushPromises()
  await flushPromises()
  return wrapper
}

// ─── Tests ───────────────────────────────────────────────────────────────────

describe('PropertyForm — country-adaptive location section', () => {
  beforeEach(() => {
    getUISchemaMock.mockReset()
  })

  it('renders the legacy 4-field layout when the pack contributes no schema', async () => {
    getUISchemaMock.mockResolvedValue(EMPTY_SCHEMA)
    const wrapper = await mountForm()

    // Legacy hardcoded inputs are present.
    expect(wrapper.find('[data-testid="property-address"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="property-city"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="property-region"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="property-postal-code"]').exists()).toBe(true)

    // No schema-driven CI fields.
    expect(wrapper.find('[data-testid="property-address-field-commune"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="property-address-field-lot"]').exists()).toBe(false)
  })

  it('renders the schema-driven CI fields (and no legacy inputs) when the pack contributes property_address', async () => {
    getUISchemaMock.mockResolvedValue(CI_SCHEMA)
    const wrapper = await mountForm()

    // All 8 CI schema fields present.
    for (const key of ['address', 'landmark', 'municipality', 'lot_number', 'block', 'parcel', 'city', 'country']) {
      expect(
        wrapper.find(`[data-testid="property-address-field-${key}"]`).exists(),
        `expected CI schema field ${key} to render`,
      ).toBe(true)
    }

    // Legacy hardcoded inputs are NOT rendered — the schema branch fully
    // replaces them. Confirms invariant #4 (module renders by iteration,
    // not hardcoded HTML). Note: `property-address` is the legacy input's
    // data-testid; the schema-driven `address` field uses the
    // `property-address-field-address` prefix, so this assertion is
    // unambiguous.
    expect(wrapper.find('input[data-testid="property-address"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="property-region"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="property-postal-code"]').exists()).toBe(false)
  })

  it('clusters cadastral fields (lot / ilot / parcelle) under one fieldset legend', async () => {
    getUISchemaMock.mockResolvedValue(CI_SCHEMA)
    const wrapper = await mountForm()

    const fieldset = wrapper.find(
      '[data-testid="property-address-group-country_forms.address.groups.cadastral_ci"]',
    )
    expect(fieldset.exists()).toBe(true)
    expect(fieldset.element.tagName).toBe('FIELDSET')

    // The three cadastral fields are children of the same fieldset.
    for (const key of ['lot_number', 'block', 'parcel']) {
      expect(
        fieldset.find(`[data-testid="property-address-field-${key}"]`).exists(),
        `expected ${key} inside the cadastral fieldset`,
      ).toBe(true)
    }

    // Fields OUTSIDE the group stay outside the fieldset.
    expect(fieldset.find('[data-testid="property-address-field-municipality"]').exists()).toBe(false)
    expect(fieldset.find('[data-testid="property-address-field-city"]').exists()).toBe(false)
  })

  it('renders readonly_country as a locked static-text control (not an input)', async () => {
    getUISchemaMock.mockResolvedValue(CI_SCHEMA)
    const wrapper = await mountForm()

    const wrap = wrapper.find('[data-testid="property-address-field-country"]')
    expect(wrap.exists()).toBe(true)
    // No editable input for country.
    expect(wrap.find('input').exists()).toBe(false)
    expect(wrap.find('select').exists()).toBe(false)
    // Localized country name is present (from the CI value + COUNTRY_NAMES map).
    expect(wrap.text()).toContain("Côte d'Ivoire")
  })

  it('falls back to the legacy layout when the schema fetch rejects (network / server error)', async () => {
    getUISchemaMock.mockRejectedValue(new Error('boom'))
    const wrapper = await mountForm()

    // Legacy inputs render on failure — pack contribution is best-effort.
    expect(wrapper.find('[data-testid="property-address"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="property-city"]').exists()).toBe(true)
  })
})
