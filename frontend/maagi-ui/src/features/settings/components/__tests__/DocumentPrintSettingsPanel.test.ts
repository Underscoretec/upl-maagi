import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import configuration from '@/locales/enhanced/en/configuration.json'

const requestChangeReason = vi.fn()
vi.mock('@/composables/useChangeReason', () => ({ requestChangeReason: (...a: unknown[]) => requestChangeReason(...a) }))
const getEffective = vi.fn()
const setKnobs = vi.fn()
vi.mock('@/services/configApi', () => ({
  configApi: { getEffective: (...a: unknown[]) => getEffective(...a), setKnobs: (...a: unknown[]) => setKnobs(...a) },
}))

const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { configuration } } })

async function mountPanel() {
  const { default: Panel } = await import('../DocumentPrintSettingsPanel.vue')
  const w = mount(Panel, { global: { plugins: [i18n] } })
  await flushPromises()
  return w
}

describe('DocumentPrintSettingsPanel', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    getEffective.mockResolvedValue({
      knobs: [
        { key: 'documents.print.legal_line', value: true },
        { key: 'documents.print.payment_details', value: false },
      ],
    })
    requestChangeReason.mockResolvedValue('Agency asked')
    setKnobs.mockResolvedValue(undefined)
  })

  it('shows the agency settings, save disabled until something changes', async () => {
    const w = await mountPanel()
    expect(w.get('[data-testid="docprint-legal-line"]').attributes('aria-checked')).toBe('true')
    expect(w.get('[data-testid="docprint-payment-details"]').attributes('aria-checked')).toBe('false')
    expect(w.get('[data-testid="docprint-save"]').attributes('disabled')).toBeDefined()
  })

  it('saves both switches with a reason', async () => {
    const w = await mountPanel()
    await w.get('[data-testid="docprint-legal-line"]').trigger('click')
    await w.get('[data-testid="docprint-save"]').trigger('click')
    await flushPromises()
    expect(setKnobs).toHaveBeenCalledWith(
      [
        { key: 'documents.print.legal_line', value: false },
        { key: 'documents.print.payment_details', value: false },
      ],
      'Agency asked'
    )
    expect(w.find('[data-testid="docprint-saved"]').exists()).toBe(true)
  })

  it('saves nothing when the reason is dismissed', async () => {
    requestChangeReason.mockResolvedValue(null)
    const w = await mountPanel()
    await w.get('[data-testid="docprint-payment-details"]').trigger('click')
    await w.get('[data-testid="docprint-save"]').trigger('click')
    await flushPromises()
    expect(setKnobs).not.toHaveBeenCalled()
  })
})
