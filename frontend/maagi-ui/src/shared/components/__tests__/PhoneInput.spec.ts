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
    expect(number.value).toBe('612345678')
  })

  it('strips formatting (spaces / dashes / parens) from the parsed input', async () => {
    const w = mountInput({ modelValue: '+225 07-12-34-56-78' })
    await flushPromises()
    const number = w.find('[data-testid="phone-input-number"]').element as HTMLInputElement
    expect(number.value).toBe('0712345678')
  })

  it('re-parses when modelValue changes externally (parent form reset)', async () => {
    const w = mountInput({ modelValue: '+225712345678' })
    await flushPromises()

    await w.setProps({ modelValue: '+33612345678' })
    await flushPromises()

    const country = w.find('[data-testid="phone-input-country"]').element as HTMLSelectElement
    const number = w.find('[data-testid="phone-input-number"]').element as HTMLInputElement
    expect(country.value).toBe('FR')
    expect(number.value).toBe('612345678')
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
