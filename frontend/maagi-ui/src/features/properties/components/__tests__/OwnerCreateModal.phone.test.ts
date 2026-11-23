/**
 * OwnerCreateModal — phone field wiring (item #4 + 4a).
 *
 * Covers the modal's job of:
 *  1. Fetching both the phone UI schema (label + hint) AND the
 *     default dial code (country picker seed) in parallel.
 *  2. Passing the resolved dial code down to <PhoneInput>.
 *  3. Rendering the pack-driven label + hint above the input, with
 *     the legacy fallback ("Phone Number") preserved when the pack
 *     contributes nothing.
 *  4. Not blocking on either request — any failure = silent fallback.
 *
 * PhoneInput itself is stubbed here (it has its own dedicated spec).
 * The stub just exposes what props it received so we can assert the
 * modal passes the fetched dial code through.
 */

import { describe, it, expect, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { defineComponent, watchEffect } from 'vue'

import OwnerCreateModal from '../OwnerCreateModal.vue'
import type { UISchema } from '@/services/customizationsApi'

// ─── Fixtures ────────────────────────────────────────────────────────────────

const EMPTY_SCHEMA: UISchema = { name: 'phone', fields: [], empty: true }

const CI_SCHEMA: UISchema = {
  name: 'phone',
  empty: false,
  fields: [
    {
      key: 'phone',
      input: 'phone',
      required: false,
      labelKey: 'country_forms.phone.label_ci',
      hintKey: 'country_forms.phone.hint_ci',
    },
  ],
}

// ─── Mocks ───────────────────────────────────────────────────────────────────

const getUISchemaMock = vi.fn()
const getDefaultDialCodeMock = vi.fn()

vi.mock('@/services/customizationsApi', async () => {
  const actual = await vi.importActual<typeof import('@/services/customizationsApi')>(
    '@/services/customizationsApi',
  )
  return {
    ...actual,
    customizationsApi: {
      getUISchema: (name: string) => getUISchemaMock(name),
      getDefaultDialCode: () => getDefaultDialCodeMock(),
    },
  }
})

// PhoneInput stub — captures the props it was mounted with so tests
// can assert defaultDialCode threading.
const capturedProps: Record<string, unknown>[] = []
const PhoneInputStub = defineComponent({
  name: 'PhoneInput',
  props: ['modelValue', 'defaultDialCode', 'id', 'required', 'hintId'],
  setup(props) {
    // Re-capture on every prop change so the tests can assert the
    // final state after the modal's async fetches resolve.
    watchEffect(() => {
      capturedProps.push({ ...props })
    })
    return () => null
  },
})

// ─── Helpers ─────────────────────────────────────────────────────────────────

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  fallbackLocale: 'en',
  messages: {
    en: {
      country_forms: {
        phone: {
          label_ci: 'Phone',
          hint_ci: 'Local format e.g. 07 12 34 56 78, or +33… for overseas numbers',
        },
      },
    },
  },
})

async function mountModal(): Promise<VueWrapper> {
  capturedProps.length = 0
  const wrapper = mount(OwnerCreateModal, {
    global: {
      plugins: [i18n],
      stubs: {
        UsersIcon: true,
        PhoneInput: PhoneInputStub,
      },
    },
  })
  await flushPromises()
  await flushPromises()
  return wrapper
}

// ─── Tests ───────────────────────────────────────────────────────────────────

describe('OwnerCreateModal — phone field wiring', () => {
  it('renders the pack label + hint when the country pack contributes a phone schema', async () => {
    getUISchemaMock.mockResolvedValue(CI_SCHEMA)
    getDefaultDialCodeMock.mockResolvedValue('+225')
    const wrapper = await mountModal()

    const phoneLabel = wrapper.find('[data-testid="owner-phone-label"]')
    expect(phoneLabel.exists()).toBe(true)
    expect(phoneLabel.text()).toContain('Phone')

    const hint = wrapper.find('[data-testid="owner-phone-hint"]')
    expect(hint.exists()).toBe(true)
    expect(hint.text()).toContain('Local format')
    expect(hint.text()).toContain('overseas')
  })

  it('passes the fetched default dial code down to <PhoneInput>', async () => {
    getUISchemaMock.mockResolvedValue(CI_SCHEMA)
    getDefaultDialCodeMock.mockResolvedValue('+225')
    await mountModal()

    // At least one PhoneInput mount happens — the last captured props
    // reflect the state after the async fetches resolved.
    expect(capturedProps.length).toBeGreaterThan(0)
    const lastProps = capturedProps[capturedProps.length - 1]
    expect(lastProps.defaultDialCode).toBe('+225')
  })

  it('renders the legacy label when the pack contributes no schema', async () => {
    getUISchemaMock.mockResolvedValue(EMPTY_SCHEMA)
    getDefaultDialCodeMock.mockResolvedValue('')
    const wrapper = await mountModal()

    expect(wrapper.find('[data-testid="owner-phone-label"]').text()).toContain('Phone Number')
    expect(wrapper.find('[data-testid="owner-phone-hint"]').exists()).toBe(false)
  })

  it('passes an empty defaultDialCode down when the tenant has no country pack', async () => {
    getUISchemaMock.mockResolvedValue(EMPTY_SCHEMA)
    getDefaultDialCodeMock.mockResolvedValue('')
    await mountModal()

    const lastProps = capturedProps[capturedProps.length - 1]
    expect(lastProps.defaultDialCode).toBe('')
  })

  it('falls back to the legacy label + empty dial code when both requests fail', async () => {
    getUISchemaMock.mockRejectedValue(new Error('schema down'))
    getDefaultDialCodeMock.mockRejectedValue(new Error('dial code down'))
    const wrapper = await mountModal()

    expect(wrapper.find('[data-testid="owner-phone-label"]').text()).toContain('Phone Number')
    expect(wrapper.find('[data-testid="owner-phone-hint"]').exists()).toBe(false)
    const lastProps = capturedProps[capturedProps.length - 1]
    expect(lastProps.defaultDialCode).toBe('')
  })

  it('still renders + threads the dial code when only the schema fetch fails', async () => {
    getUISchemaMock.mockRejectedValue(new Error('schema down'))
    getDefaultDialCodeMock.mockResolvedValue('+33')
    const wrapper = await mountModal()

    // Schema failure = legacy label. Dial code still flows through.
    expect(wrapper.find('[data-testid="owner-phone-label"]').text()).toContain('Phone Number')
    const lastProps = capturedProps[capturedProps.length - 1]
    expect(lastProps.defaultDialCode).toBe('+33')
  })
})
