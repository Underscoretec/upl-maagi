/**
 * Sign-in with a phone number: the country is guessed and shown in front of
 * the number, so a local number is sent in international form.
 */
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { createPinia, setActivePinia } from 'pinia'

const h = vi.hoisted(() => ({
  discover: vi.fn(),
  publicDefaults: vi.fn(),
}))
vi.mock('vue-router', () => ({
  useRouter: () => ({ push: vi.fn() }),
  useRoute: () => ({ query: {} }),
}))
vi.mock('@/router', () => ({ isSelfSignupEnabled: false }))
vi.mock('@/services/customizationsApi', () => ({
  customizationsApi: { getPublicPhoneDefaults: h.publicDefaults, getPhoneDefaults: vi.fn() },
}))
vi.mock('@/services/authDiscovery.service', () => ({
  authDiscoveryService: {
    validateIdentifier: () => ({ valid: true }),
    discover: h.discover,
  },
}))
vi.mock('@/services/passkey.service', () => ({ passkeyService: { isSupported: () => false } }))
vi.mock('@/services/magicLink.service', () => ({ magicLinkService: {} }))

import UnifiedLoginView from '../UnifiedLoginView.vue'
import { resetPhoneDefaultsCache } from '@/composables/usePhoneDefaults'

const i18n = createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false, messages: { en: {} } })

function mountView() {
  return mount(UnifiedLoginView, {
    global: {
      plugins: [i18n],
      stubs: { OTPVerificationForm: { props: ['phoneNumber'], template: '<div data-testid="otp-form">{{ phoneNumber }}</div>' }, TenantSelectModal: true, ErrorAlert: { props: ['message'], template: '<p data-testid="error">{{ message }}</p>' }, RouterLink: true },
    },
  })
}

beforeEach(() => {
  setActivePinia(createPinia())
  resetPhoneDefaultsCache()
  vi.clearAllMocks()
  vi.mocked(window.localStorage.getItem).mockImplementation(() => null) // no last sign-in country
  h.publicDefaults.mockResolvedValue({ dial_code: '+225', preferred_countries: ['CI', 'SN'] })
  h.discover.mockResolvedValue({ identifierType: 'phone', availableMethods: [] })
})

describe('UnifiedLoginView — phone sign-in', () => {
  it("sends a local number with the platform's country when nothing else is known", async () => {
    const w = mountView()
    await flushPromises()
    await w.find('[data-testid="sign-in-identifier"]').setValue('07 07 08 00 21')
    expect((w.find('[data-testid="sign-in-phone-country"]').element as HTMLSelectElement).value).toBe('CI')
    await w.find('form').trigger('submit')
    await flushPromises()
    expect(h.discover).toHaveBeenCalledWith('+2250707080021')
    expect(w.find('[data-testid="otp-form"]').text()).toBe('+2250707080021')
  })

  it('uses the country of the last phone sign-in on this device', async () => {
    // The test setup replaces localStorage with a mock: answer the one read.
    vi.mocked(window.localStorage.getItem).mockImplementation((k: string) => (k === 'maagi_sign_in_phone_country' ? 'FR' : null))
    const w = mountView()
    await flushPromises()
    await w.find('[data-testid="sign-in-identifier"]').setValue('06 12 34 56 78')
    await w.find('form').trigger('submit')
    await flushPromises()
    expect(h.discover).toHaveBeenCalledWith('+33612345678')
  })

  it('a number typed with + keeps its own country', async () => {
    const w = mountView()
    await flushPromises()
    await w.find('[data-testid="sign-in-identifier"]').setValue('+33 6 12 34 56 78')
    expect((w.find('[data-testid="sign-in-phone-country"]').element as HTMLSelectElement).value).toBe('FR')
  })

  it('refuses a number too short for the country, before any code is sent', async () => {
    const w = mountView()
    await flushPromises()
    await w.find('[data-testid="sign-in-identifier"]').setValue('0707')
    await w.find('form').trigger('submit')
    await flushPromises()
    expect(h.discover).not.toHaveBeenCalled()
    expect(w.find('[data-testid="error"]').text()).toBe('phoneInput.errors.tooShort')
  })

  it("names the country when the number is not one of the country's", async () => {
    const w = mountView()
    await flushPromises()
    await w.find('[data-testid="sign-in-identifier"]').setValue('+225 03 01 01 01 01')
    await w.find('form').trigger('submit')
    await flushPromises()
    expect(h.discover).not.toHaveBeenCalled()
    expect(w.find('[data-testid="error"]').text()).toBe('phoneInput.errors.invalidForCountry')
  })

  it('shows only the flag and dial code of the chosen country, as the forms do', async () => {
    const w = mountView()
    await flushPromises()
    await w.find('[data-testid="sign-in-identifier"]').setValue('07 07 08 00 21')
    expect(w.find('[data-testid="sign-in-phone-country-display"]').text()).toBe('🇨🇮 +225')
  })

  it('shows no country picker for an email address', async () => {
    const w = mountView()
    await flushPromises()
    await w.find('[data-testid="sign-in-identifier"]').setValue('awa@example.com')
    expect(w.find('[data-testid="sign-in-phone-country"]').exists()).toBe(false)
  })
})
