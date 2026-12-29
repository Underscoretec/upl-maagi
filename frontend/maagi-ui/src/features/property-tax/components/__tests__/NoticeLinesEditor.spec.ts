import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { nextTick, ref } from 'vue'
import en from '@/locales/enhanced/en/tax.json'
import NoticeLinesEditor from '../NoticeLinesEditor.vue'
import { emptyNoticeLine, type NoticeLineDraft } from '../../utils/taxFiles'

const i18n = createI18n({ legacy: false, locale: 'en', fallbackLocale: 'en', messages: { en: { tax: en } } })

const natureCodes = [
  { code: '000', label: 'Terrain nu sans revenu' },
  { code: '101', label: 'Revenu foncier bâti', component: 'irf' }
]

function mountEditor() {
  const lines = ref<NoticeLineDraft[]>([emptyNoticeLine()])
  const wrapper = mount(NoticeLinesEditor, {
    props: {
      modelValue: lines.value,
      'onUpdate:modelValue': (v: NoticeLineDraft[]) => (lines.value = v),
      natureCodes,
      currency: 'XOF',
      componentLabel: (code: string) => code.toUpperCase()
    },
    global: { plugins: [i18n] }
  })
  return { wrapper, lines }
}

describe('NoticeLinesEditor', () => {
  it('fills the nature of a known code and computes the amount from base and rate', async () => {
    const { wrapper, lines } = mountEditor()
    await wrapper.get('[data-testid="notice-line-code-0"]').setValue('000')
    expect(lines.value[0].nature_label).toBe('Terrain nu sans revenu')
    await wrapper.get('[data-testid="notice-line-base-0"]').setValue('29700000')
    await wrapper.get('[data-testid="notice-line-rate-0"]').setValue('1')
    expect(lines.value[0].amount).toBe(297000)
    // An unmapped code is flagged, never linked to a tax.
    expect(wrapper.get('[data-testid="notice-line-link-0"]').text()).toBe('Not linked to a tax')
  })

  it('shows the tax a mapped code counts as, and keeps an amount the user typed', async () => {
    const { wrapper, lines } = mountEditor()
    await wrapper.get('[data-testid="notice-line-code-0"]').setValue('101')
    expect(wrapper.get('[data-testid="notice-line-link-0"]').text()).toBe('Counts as IRF')
    await wrapper.get('[data-testid="notice-line-amount-0"]').setValue('12345')
    await wrapper.get('[data-testid="notice-line-base-0"]').setValue('1000000')
    await wrapper.get('[data-testid="notice-line-rate-0"]').setValue('3')
    expect(lines.value[0].amount).toBe(12345)
  })

  it('adds and removes lines', async () => {
    const { wrapper, lines } = mountEditor()
    await wrapper.get('[data-testid="notice-line-add"]').trigger('click')
    await nextTick()
    expect(lines.value).toHaveLength(2)
    await wrapper.get('[data-testid="notice-line-remove-1"]').trigger('click')
    expect(lines.value).toHaveLength(1)
  })
})
