/**
 * Prospect create/edit forms: the Title (civilité) select flows into the payload.
 * Create omits it when empty; edit always sends it ('' clears the stored title).
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import enProspects from '@/locales/enhanced/en/prospects.json'
import enSalutation from '@/locales/enhanced/en/salutation.json'
import commonEn from '@/locales/enhanced/en/common.json'
import { chooseSelectOption, openSelectMenu } from '@/test-utils/selectMenu'

const createProspect = vi.fn().mockResolvedValue({ id: 'prospect-1' })
const updateProspect = vi.fn().mockResolvedValue({ id: 'prospect-1' })
vi.mock('@/composables/useProspects', () => ({
  useProspects: () => ({ createProspect, updateProspect }),
}))
vi.mock('@/utils/currency', () => ({ getDefaultCurrency: () => 'XOF' }))

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  messages: { en: { prospects: enProspects, salutation: enSalutation, common: commonEn } },
})

describe('Prospect forms — salutation', () => {
  afterEach(() => {
    document.body.innerHTML = ''
  })

  beforeEach(() => vi.clearAllMocks())

  async function fillCreate(wrapper: any) {
    const texts = wrapper.findAll('input[type="text"]')
    await texts[0].setValue('p@example.com')
    await texts[1].setValue('Ada')
    await texts[2].setValue('Lovelace')
    await wrapper.find('input[type="tel"]').setValue('+2250700000000')
  }

  it('create sends the chosen salutation code', async () => {
    const Modal = (await import('../CreateProspectModal.vue')).default
    const wrapper = mount(Modal, { global: { plugins: [i18n] }, attachTo: document.body })
    await fillCreate(wrapper)
    await chooseSelectOption('prospect-salutation', 'mrs')
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(createProspect.mock.calls[0][0].salutation).toBe('mrs')
  })

  it('create omits the salutation when none is chosen', async () => {
    const Modal = (await import('../CreateProspectModal.vue')).default
    const wrapper = mount(Modal, { global: { plugins: [i18n] }, attachTo: document.body })
    await fillCreate(wrapper)
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(createProspect.mock.calls[0][0].salutation).toBeUndefined()
  })

  const prospect = {
    id: 'prospect-1', email: 'p@example.com', first_name: 'Ada', last_name: 'Lovelace',
    phone_number: '+2250700000000', salutation: 'dr', status: 'prospect', source: 'website',
  }

  it('edit pre-fills the stored salutation and sends the change', async () => {
    const Modal = (await import('../modals/EditProspectModal.vue')).default
    const wrapper = mount(Modal, { props: { prospect: prospect as any }, global: { plugins: [i18n] }, attachTo: document.body })
    await flushPromises()
    await openSelectMenu('prospect-salutation')
    expect(document.querySelector('[data-testid="prospect-salutation-option-dr"]')?.getAttribute('aria-selected')).toBe('true')
    await chooseSelectOption('prospect-salutation', 'pr')
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(updateProspect.mock.calls[0][1].salutation).toBe('pr')
  })

  it('edit sends "" to clear the salutation', async () => {
    const Modal = (await import('../modals/EditProspectModal.vue')).default
    const wrapper = mount(Modal, { props: { prospect: prospect as any }, global: { plugins: [i18n] }, attachTo: document.body })
    await flushPromises()
    await chooseSelectOption('prospect-salutation', '')
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(updateProspect.mock.calls[0][1].salutation).toBe('')
  })
})
