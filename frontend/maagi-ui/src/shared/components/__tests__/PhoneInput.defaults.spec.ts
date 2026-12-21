/**
 * PhoneInput — the agency's defaults and country-aware numbers:
 *  - with no defaultDialCode given, the agency's dial code seeds the picker
 *    and its preferred countries are listed first;
 *  - a complete local number is stored the way its country writes it
 *    (Côte d'Ivoire keeps the leading 0, France drops it).
 */
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'

const api = vi.hoisted(() => ({
  getPhoneDefaults: vi.fn(),
  getPublicPhoneDefaults: vi.fn(),
}))
vi.mock('@/services/customizationsApi', () => ({ customizationsApi: api }))

import PhoneInput from '../PhoneInput.vue'
import { resetPhoneDefaultsCache } from '@/composables/usePhoneDefaults'

const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: {} } })

function mountInput(props: Record<string, unknown> = {}) {
  return mount(PhoneInput, { props: { modelValue: '', ...props }, global: { plugins: [i18n] } })
}

beforeEach(() => {
  resetPhoneDefaultsCache()
  vi.clearAllMocks()
  api.getPhoneDefaults.mockResolvedValue({ dial_code: '+225', country: 'CI', preferred_countries: ['CI', 'SN', 'FR'] })
})

describe('PhoneInput — agency defaults', () => {
  it("seeds the picker with the agency's dial code and lists its preferred countries first", async () => {
    const w = mountInput()
    await flushPromises()
    expect((w.find('[data-testid="phone-input-country"]').element as HTMLSelectElement).value).toBe('CI')
    const preferred = w.findAll('[data-testid^="phone-input-preferred-"]').map((o) => o.attributes('value'))
    expect(preferred).toEqual(['CI', 'SN', 'FR'])
  })

  it('does not ask the agency when the parent passes both defaults', async () => {
    mountInput({ defaultDialCode: '+33', preferredCountries: [] })
    await flushPromises()
    expect(api.getPhoneDefaults).not.toHaveBeenCalled()
  })

  it('keeps the field usable without defaults when the agency read fails', async () => {
    api.getPhoneDefaults.mockRejectedValue(new Error('offline'))
    const w = mountInput()
    await flushPromises()
    expect((w.find('[data-testid="phone-input-country"]').element as HTMLSelectElement).value).toBe('')
  })
})

describe('PhoneInput — numbers read the way the country writes them', () => {
  it("keeps Côte d'Ivoire's leading 0", async () => {
    const w = mountInput({ defaultDialCode: '+225', preferredCountries: [] })
    await flushPromises()
    await w.find('[data-testid="phone-input-number"]').setValue('07 07 08 00 21')
    expect(w.emitted('update:modelValue')!.at(-1)).toEqual(['+2250707080021'])
  })

  it("drops France's trunk 0", async () => {
    const w = mountInput({ defaultDialCode: '+33', preferredCountries: [] })
    await flushPromises()
    await w.find('[data-testid="phone-input-number"]').setValue('06 12 34 56 78')
    expect(w.emitted('update:modelValue')!.at(-1)).toEqual(['+33612345678'])
  })
})
