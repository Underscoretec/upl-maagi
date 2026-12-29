import { describe, it, expect, afterEach } from 'vitest'
import { mount, type VueWrapper } from '@vue/test-utils'
import { nextTick } from 'vue'
import { createI18n } from 'vue-i18n'
import en from '@/locales/enhanced/en/salutation.json'
import fr from '@/locales/enhanced/fr/salutation.json'
import SalutationSelect from '../SalutationSelect.vue'

const i18n = (locale: 'en' | 'fr') =>
  createI18n({ legacy: false, locale, messages: { en: { salutation: en }, fr: { salutation: fr } } })

let wrapper: VueWrapper | undefined
afterEach(() => {
  wrapper?.unmount()
  document.body.innerHTML = ''
})

function mountSelect(locale: 'en' | 'fr', modelValue: string | null) {
  wrapper = mount(SalutationSelect, {
    props: { modelValue },
    attrs: { id: 'sal', class: 'input', 'data-testid': 'sal-select' },
    global: { plugins: [i18n(locale)] },
    attachTo: document.body,
  })
  return wrapper
}

const open = async () => {
  document.querySelector<HTMLElement>('[data-testid="sal-select"]')!.click()
  await nextTick()
}
const values = () => [...document.querySelectorAll('[role="option"]')].map((o) => o.getAttribute('data-testid')!.replace('sal-select-option-', ''))

describe('SalutationSelect', () => {
  it('offers no title plus the six titles in French, in order', async () => {
    mountSelect('fr', '')
    await open()
    expect(values()).toEqual(['', 'mr', 'mrs', 'miss', 'dr', 'me', 'pr'])
    expect(document.querySelector('[data-testid="sal-select-option-mr"]')!.textContent).toContain('M.')
  })

  it('leaves out Me in English, which has no English form', async () => {
    mountSelect('en', '')
    await open()
    expect(values()).toEqual(['', 'mr', 'mrs', 'miss', 'dr', 'pr'])
  })

  it('keeps Me in English when the record already has it', async () => {
    mountSelect('en', 'me')
    await open()
    expect(values()).toContain('me')
    expect(document.querySelector('[data-testid="sal-select-option-me"]')!.getAttribute('aria-selected')).toBe('true')
  })

  it('shows the current title, and the empty choice for null', () => {
    const withCode = mountSelect('en', 'mrs')
    expect(withCode.get('[data-testid="sal-select"]').text()).toContain('Mrs')
    withCode.unmount()
    const none = mountSelect('en', null)
    expect(none.get('[data-testid="sal-select"]').text()).toContain(en.none)
  })

  it('takes the id and does not carry the input class onto the menu', () => {
    const w = mountSelect('en', '')
    expect(w.get('#sal').exists()).toBe(true)
    expect(w.classes()).not.toContain('input')
  })

  it('emits the chosen code, and an empty string when cleared', async () => {
    const w = mountSelect('en', 'mr')
    await open()
    ;(document.querySelector('[data-testid="sal-select-option-dr"]') as HTMLElement).click()
    await nextTick()
    await open()
    ;(document.querySelector('[data-testid="sal-select-option-"]') as HTMLElement).click()
    expect(w.emitted('update:modelValue')).toEqual([['dr'], ['']])
  })
})
