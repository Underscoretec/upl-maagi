/**
 * Registration uses the shared phone field: the number is checked against the
 * chosen country and the form refuses to submit while it is invalid.
 */
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { createPinia, setActivePinia } from 'pinia'

const h = vi.hoisted(() => ({ publicDefaults: vi.fn() }))
vi.mock('vue-router', () => ({ useRouter: () => ({ push: vi.fn() }) }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ register: vi.fn() }) }))
vi.mock('@/services/customizationsApi', () => ({
  customizationsApi: { getPublicPhoneDefaults: h.publicDefaults, getPhoneDefaults: vi.fn() },
}))

import RegisterForm from '../RegisterForm.vue'
import { resetPhoneDefaultsCache } from '@/composables/usePhoneDefaults'

const i18n = createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false, messages: { en: {} } })

beforeEach(() => {
  setActivePinia(createPinia())
  resetPhoneDefaultsCache()
  h.publicDefaults.mockResolvedValue({ dial_code: '+225', preferred_countries: ['CI'] })
})

describe('RegisterForm phone field', () => {
  it('uses PhoneInput wired to the phone label, with the platform defaults', async () => {
    const w = mount(RegisterForm, { global: { plugins: [i18n], stubs: { RouterLink: true } } })
    await flushPromises()
    expect(h.publicDefaults).toHaveBeenCalled()
    expect(w.find('label[for="phone"]').exists()).toBe(true)
    expect(w.find('#phone').attributes('data-testid')).toBe('phone-input-number')
  })

  it('marks the number invalid (blocking native submit) when it is not a real number', async () => {
    const w = mount(RegisterForm, { global: { plugins: [i18n], stubs: { RouterLink: true } }, attachTo: document.body })
    await flushPromises()
    const input = w.find('[data-testid="phone-input-number"]')
    await input.setValue('123')
    await flushPromises()
    expect((input.element as HTMLInputElement).validity.valid).toBe(false)
    await input.setValue('07 07 08 00 21')
    await flushPromises()
    expect((input.element as HTMLInputElement).validity.valid).toBe(true)
    w.unmount()
  })
})
