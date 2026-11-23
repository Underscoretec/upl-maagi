import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import configuration from '@/locales/enhanced/en/configuration.json'
import payLink from '@/locales/enhanced/en/payLink.json'

const requestChangeReason = vi.fn()
vi.mock('@/composables/useChangeReason', () => ({ requestChangeReason: (...a: unknown[]) => requestChangeReason(...a) }))
const getEffective = vi.fn()
const setKnobs = vi.fn()
vi.mock('@/services/configApi', () => ({
  configApi: { getEffective: (...a: unknown[]) => getEffective(...a), setKnobs: (...a: unknown[]) => setKnobs(...a) },
}))

const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { configuration, payLink } } })

async function mountPanel() {
  const { default: Panel } = await import('../PaymentLinksSettingsPanel.vue')
  const w = mount(Panel, { global: { plugins: [i18n] } })
  await flushPromises()
  return w
}

describe('PaymentLinksSettingsPanel', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    getEffective.mockResolvedValue({
      knobs: [
        { key: 'payments.links.auto_send_with_notice', value: true },
        { key: 'payments.links.channel', value: 'whatsapp' },
        { key: 'payments.links.manual_validity_hours', value: 72 },
      ],
    })
    requestChangeReason.mockResolvedValue('Agency policy review')
    setKnobs.mockResolvedValue(undefined)
  })

  it('shows the agency settings and keeps save disabled until something changes', async () => {
    const w = await mountPanel()
    expect(w.get('[data-testid="plset-auto-send"]').attributes('aria-checked')).toBe('true')
    expect(w.get('[data-testid="plset-channel-whatsapp"]').classes()).toContain('bg-primary-50')
    expect((w.get('[data-testid="plset-validity"]').element as HTMLSelectElement).value).toBe('72')
    expect(w.get('[data-testid="plset-save"]').attributes('disabled')).toBeDefined()
  })

  it('saves all three settings in one change, with a reason', async () => {
    const w = await mountPanel()
    await w.get('[data-testid="plset-auto-send"]').trigger('click')
    await w.get('[data-testid="plset-channel-sms"]').trigger('click')
    await w.get('[data-testid="plset-validity"]').setValue('168')
    await w.get('[data-testid="plset-save"]').trigger('click')
    await flushPromises()
    expect(setKnobs).toHaveBeenCalledWith(
      [
        { key: 'payments.links.auto_send_with_notice', value: false },
        { key: 'payments.links.channel', value: 'sms' },
        { key: 'payments.links.manual_validity_hours', value: 168 },
      ],
      'Agency policy review'
    )
    expect(w.find('[data-testid="plset-saved"]').exists()).toBe(true)
  })

  it('does not save without a reason', async () => {
    requestChangeReason.mockResolvedValue(null)
    const w = await mountPanel()
    await w.get('[data-testid="plset-channel-email"]').trigger('click')
    await w.get('[data-testid="plset-save"]').trigger('click')
    await flushPromises()
    expect(setKnobs).not.toHaveBeenCalled()
  })
})
