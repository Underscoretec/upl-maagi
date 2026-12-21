import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import en from '@/locales/enhanced/en/salutation.json'
import fr from '@/locales/enhanced/fr/salutation.json'
import SalutationSelect from '../SalutationSelect.vue'

const i18n = (locale: 'en' | 'fr') =>
  createI18n({ legacy: false, locale, messages: { en: { salutation: en }, fr: { salutation: fr } } })

const values = (w: ReturnType<typeof mount>) => w.findAll('option').map((o) => (o.element as HTMLOptionElement).value)

describe('SalutationSelect', () => {
  it('offers no title plus the six titles in French, in order', () => {
    const w = mount(SalutationSelect, { props: { modelValue: '' }, global: { plugins: [i18n('fr')] } })
    expect(values(w)).toEqual(['', 'mr', 'mrs', 'miss', 'dr', 'me', 'pr'])
    expect(w.findAll('option')[1].text()).toBe('M.')
  })

  it('leaves out Me in English, which has no English form', () => {
    const w = mount(SalutationSelect, { props: { modelValue: '' }, global: { plugins: [i18n('en')] } })
    expect(values(w)).toEqual(['', 'mr', 'mrs', 'miss', 'dr', 'pr'])
  })

  it('keeps Me in English when the record already has it', () => {
    const w = mount(SalutationSelect, { props: { modelValue: 'me' }, global: { plugins: [i18n('en')] } })
    expect(values(w)).toContain('me')
    expect((w.element as HTMLSelectElement).value).toBe('me')
  })

  it('shows the current code, and nothing selected for null', () => {
    const withCode = mount(SalutationSelect, { props: { modelValue: 'mrs' }, global: { plugins: [i18n('en')] } })
    expect((withCode.element as HTMLSelectElement).value).toBe('mrs')
    const none = mount(SalutationSelect, { props: { modelValue: null }, global: { plugins: [i18n('en')] } })
    expect((none.element as HTMLSelectElement).value).toBe('')
  })

  it('emits the chosen code, and an empty string when cleared', async () => {
    const w = mount(SalutationSelect, { props: { modelValue: '' }, global: { plugins: [i18n('en')] } })
    await w.setValue('dr')
    await w.setValue('')
    expect(w.emitted('update:modelValue')).toEqual([['dr'], ['']])
  })
})
