/**
 * PhoneInput — country picker + local-number input bound to a single
 * E.164 string via v-model.
 *
 * Covers:
 *  1. Empty modelValue + defaultDialCode="+225" → picker starts at CI.
 *  2. Empty modelValue + no default → picker starts at International ("").
 *  3. Non-empty modelValue → parsed by longest-prefix match, picker
 *     shows the correct country + local number populated.
 *  4. Country change emits new E.164 with the new dial code.
 *  5. Local number change emits new E.164 (formatting stripped).
 *  6. Empty local + no country → emits "" (empty phone).
 *  7. Late-arriving defaultDialCode adopted only when user hasn't
 *     touched the picker AND modelValue is still empty.
 *  8. External modelValue reset re-parses (parent-driven form reset).
 *  9. The closed picker shows only the flag and dial code.
 * 10. A number that does not fit the country is refused (custom validity,
 *     message after blur, update:valid).
 */

import { describe, it, expect } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'

import PhoneInput from '../PhoneInput.vue'

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  fallbackLocale: 'en',
  messages: {
    en: {
      phoneInput: {
        countryLabel: 'Country',
        international: 'International',
        numberPlaceholder: '+225 07 12 34 56 78',
      },
    },
  },
})

function mountInput(props: Record<string, unknown> = {}) {
  return mount(PhoneInput, {
    props: {
      modelValue: '',
      ...props,
    },
    global: { plugins: [i18n] },
  })
}

describe('PhoneInput — country picker default', () => {
  it('seeds the picker from defaultDialCode when modelValue is empty', async () => {
    const w = mountInput({ defaultDialCode: '+225' })
    await flushPromises()
    const select = w.find('[data-testid="phone-input-country"]').element as HTMLSelectElement
    expect(select.value).toBe('CI')
  })

  it('falls back to International ("") when neither modelValue nor defaultDialCode is provided', async () => {
    const w = mountInput()
    await flushPromises()
    const select = w.find('[data-testid="phone-input-country"]').element as HTMLSelectElement
    expect(select.value).toBe('')
  })

  it('adopts a late-arriving defaultDialCode when the picker is still untouched', async () => {
    const w = mountInput()
    await flushPromises()
    let select = w.find('[data-testid="phone-input-country"]').element as HTMLSelectElement
    expect(select.value).toBe('')

    await w.setProps({ defaultDialCode: '+33' })
    await flushPromises()
    select = w.find('[data-testid="phone-input-country"]').element as HTMLSelectElement
    expect(select.value).toBe('FR')
  })

  it('does NOT adopt a late defaultDialCode after the user has picked a country', async () => {
    const w = mountInput()
    await flushPromises()

    // User picks Senegal.
    await w.find('[data-testid="phone-input-country"]').setValue('SN')

    // Parent's defaultDialCode arrives late.
    await w.setProps({ defaultDialCode: '+33' })
    await flushPromises()

    const select = w.find('[data-testid="phone-input-country"]').element as HTMLSelectElement
    // User's choice wins — no silent overwrite.
    expect(select.value).toBe('SN')
  })
})

describe('PhoneInput — modelValue parsing', () => {
  it('parses a CI E.164 into country=CI + local=712345678', async () => {
    const w = mountInput({ modelValue: '+225712345678' })
    await flushPromises()
    const country = w.find('[data-testid="phone-input-country"]').element as HTMLSelectElement
    const number = w.find('[data-testid="phone-input-number"]').element as HTMLInputElement
    expect(country.value).toBe('CI')
    expect(number.value).toBe('712345678')
  })

  it('parses a France E.164 into country=FR + local part', async () => {
    const w = mountInput({ modelValue: '+33612345678' })
    await flushPromises()
    const country = w.find('[data-testid="phone-input-country"]').element as HTMLSelectElement
    const number = w.find('[data-testid="phone-input-number"]').element as HTMLInputElement
    expect(country.value).toBe('FR')
    expect(number.value).toBe('06 12 34 56 78')
  })

  it('strips formatting (spaces / dashes / parens) from the parsed input', async () => {
    const w = mountInput({ modelValue: '+225 07-12-34-56-78' })
    await flushPromises()
    const number = w.find('[data-testid="phone-input-number"]').element as HTMLInputElement
    expect(number.value).toBe('07 12 34 5678')
  })

  it('re-parses when modelValue changes externally (parent form reset)', async () => {
    const w = mountInput({ modelValue: '+225712345678' })
    await flushPromises()

    await w.setProps({ modelValue: '+33612345678' })
    await flushPromises()

    const country = w.find('[data-testid="phone-input-country"]').element as HTMLSelectElement
    const number = w.find('[data-testid="phone-input-number"]').element as HTMLInputElement
    expect(country.value).toBe('FR')
    expect(number.value).toBe('06 12 34 56 78')
  })
})

describe('PhoneInput — emissions', () => {
  it('emits assembled E.164 when the user changes the country', async () => {
    const w = mountInput({ defaultDialCode: '+225' })
    await flushPromises()

    // Type a local number first.
    await w.find('[data-testid="phone-input-number"]').setValue('712345678')
    // Switch country to France.
    await w.find('[data-testid="phone-input-country"]').setValue('FR')

    const emits = w.emitted('update:modelValue')
    expect(emits).toBeTruthy()
    // Last emit reflects the new country + preserved local number.
    expect(emits![emits!.length - 1][0]).toBe('+33712345678')
  })

  it('emits assembled E.164 when the user types the local number', async () => {
    const w = mountInput({ defaultDialCode: '+225' })
    await flushPromises()

    await w.find('[data-testid="phone-input-number"]').setValue('712345678')

    const emits = w.emitted('update:modelValue')!
    expect(emits[emits.length - 1][0]).toBe('+225712345678')
  })

  it('strips formatting in the emitted E.164 (spaces/dashes) even if the input keeps them', async () => {
    const w = mountInput({ defaultDialCode: '+225' })
    await flushPromises()

    await w.find('[data-testid="phone-input-number"]').setValue('07 12-34 56 78')

    const emits = w.emitted('update:modelValue')!
    expect(emits[emits.length - 1][0]).toBe('+2250712345678')
  })

  it('emits "" when both country and local are empty', async () => {
    const w = mountInput({ modelValue: '+225712345678' })
    await flushPromises()

    // Clear the local number.
    await w.find('[data-testid="phone-input-number"]').setValue('')
    // Clear the country (International).
    await w.find('[data-testid="phone-input-country"]').setValue('')

    const emits = w.emitted('update:modelValue')!
    expect(emits[emits.length - 1][0]).toBe('')
  })

  it('emits the raw local part when International is selected (no dial-code prefix)', async () => {
    const w = mountInput()
    await flushPromises()

    // Picker is empty ("" = International). Typing a number should
    // emit it as-is (no phantom dial code).
    await w.find('[data-testid="phone-input-number"]').setValue('+33612345678')

    const emits = w.emitted('update:modelValue')!
    expect(emits[emits.length - 1][0]).toBe('+33612345678')
  })
})

describe('PhoneInput — compact picker', () => {
  it('shows only the flag and dial code when closed, keeping full names in the list', async () => {
    const w = mountInput({ defaultDialCode: '+225', preferredCountries: [] })
    await flushPromises()
    expect(w.find('[data-testid="phone-input-country-display"]').text()).toBe('🇨🇮 +225')
    expect(w.find('[data-testid="phone-input-country-CI"]').text()).toContain("Ivoire")
  })

  it("uses a sample number in the country's format as the placeholder", async () => {
    const w = mountInput({ defaultDialCode: '+33', preferredCountries: [] })
    await flushPromises()
    expect(w.find('[data-testid="phone-input-number"]').attributes('placeholder')).toBe('06 12 34 56 78')
  })
})

describe('PhoneInput — validation', () => {
  async function typeNumber(value: string, dialCode = '+225') {
    const w = mountInput({ defaultDialCode: dialCode, preferredCountries: [] })
    await flushPromises()
    const input = w.find('[data-testid="phone-input-number"]')
    await input.setValue(value)
    await flushPromises()
    return { w, input, el: input.element as HTMLInputElement }
  }

  it('accepts a valid Côte d\'Ivoire mobile number and groups it on blur', async () => {
    const { w, input, el } = await typeNumber('0712345678')
    await input.trigger('blur')
    expect(el.validationMessage).toBe('')
    expect(el.value).toBe('07 12 34 5678')
    expect(w.find('[data-testid="phone-input-error"]').exists()).toBe(false)
    expect(w.emitted('update:valid')!.at(-1)![0]).toBe(true)
  })

  it('refuses a number that does not fit the chosen country, once the field is left', async () => {
    const { w, input, el } = await typeNumber('0912345678')
    expect(el.validationMessage).not.toBe('')
    expect(w.find('[data-testid="phone-input-error"]').exists()).toBe(false)
    await input.trigger('blur')
    expect(w.find('[data-testid="phone-input-error"]').text()).toContain('not a valid')
    expect(el.getAttribute('aria-invalid')).toBe('true')
    expect(w.emitted('update:valid')!.at(-1)![0]).toBe(false)
  })

  it('says when the number is too short', async () => {
    const { w, input } = await typeNumber('07123')
    await input.trigger('blur')
    expect(w.find('[data-testid="phone-input-error"]').text()).toBe('This number is too short')
  })

  it('shows the message when the form is submitted without leaving the field', async () => {
    const { w, input } = await typeNumber('07123')
    await input.trigger('invalid')
    expect(w.find('[data-testid="phone-input-error"]').exists()).toBe(true)
  })

  it('asks for a country when a local number is typed under International', async () => {
    const w = mountInput({ preferredCountries: [], defaultDialCode: '' })
    await flushPromises()
    const input = w.find('[data-testid="phone-input-number"]')
    await input.setValue('0712345678')
    await input.trigger('blur')
    expect(w.find('[data-testid="phone-input-error"]').text()).toContain('Choose a country')
  })

  it('picks the country of a pasted international number', async () => {
    const w = mountInput({ preferredCountries: [], defaultDialCode: '' })
    await flushPromises()
    await w.find('[data-testid="phone-input-number"]').setValue('+33 6 12 34 56 78')
    const country = w.find('[data-testid="phone-input-country"]').element as HTMLSelectElement
    expect(country.value).toBe('FR')
    expect(w.emitted('update:modelValue')!.at(-1)![0]).toBe('+33612345678')
  })

  it('leaves an empty field valid (required is the form\'s call)', async () => {
    const { el } = await typeNumber('')
    expect(el.validationMessage).toBe('')
  })
})
