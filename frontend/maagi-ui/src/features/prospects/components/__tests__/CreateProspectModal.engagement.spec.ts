/**
 * CreateProspectModal — Slice 4: verifies the engagement-type selector flows
 * into the create payload (default rental; overridable to sales/tax).
 */
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import enProspects from '@/locales/enhanced/en/prospects.json'
import commonEn from '@/locales/enhanced/en/common.json'

const createProspect = vi.fn().mockResolvedValue({ id: 'prospect-1' })
vi.mock('@/composables/useProspects', () => ({
  useProspects: () => ({ createProspect }),
}))
vi.mock('@/utils/currency', () => ({ getDefaultCurrency: () => 'XOF' }))

const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { prospects: enProspects, common: commonEn } } })
const mountOptions = { global: { plugins: [i18n] } }

describe('CreateProspectModal — engagement type', () => {
  let CreateProspectModal: any
  beforeEach(async () => {
    vi.clearAllMocks()
    CreateProspectModal = (await import('../CreateProspectModal.vue')).default
  })

  const fillRequired = async (wrapper: any) => {
    // email, first_name, last_name are all type="text" (order matches the template).
    const texts = wrapper.findAll('input[type="text"]')
    await texts[0].setValue('p@example.com')
    await texts[1].setValue('Ada')
    await texts[2].setValue('Lovelace')
    await wrapper.find('input[type="tel"]').setValue('+2250700000000')
  }

  it('sends engagement_type=rental by default', async () => {
    const wrapper = mount(CreateProspectModal, mountOptions)
    await fillRequired(wrapper)
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(createProspect).toHaveBeenCalledTimes(1)
    expect(createProspect.mock.calls[0][0].engagement_type).toBe('rental')
  })

  it('sends the selected engagement_type', async () => {
    const wrapper = mount(CreateProspectModal, mountOptions)
    await fillRequired(wrapper)
    await wrapper.find('[data-testid="prospect-engagement-type"]').setValue('sales')
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(createProspect.mock.calls[0][0].engagement_type).toBe('sales')
  })
})
