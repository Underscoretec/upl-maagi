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
const knob = (value: unknown, level = 'platform', origin = 'inherited') => ({ knobs: [{ key: 'localization.party_titles', value, level, origin }] })

async function mountPanel() {
  const { default: Panel } = await import('../PartyTitlesSettingsPanel.vue')
  const w = mount(Panel, { global: { plugins: [i18n] } })
  await flushPromises()
  return w
}

describe('PartyTitlesSettingsPanel', () => {
  beforeEach(async () => {
    vi.clearAllMocks()
    getEffective.mockResolvedValue(knob(true))
    requestChangeReason.mockResolvedValue('Agency asked')
    setKnobs.mockResolvedValue(undefined)
    const { setPartyTitlesShown } = await import('@/utils/partyName')
    setPartyTitlesShown(true)
  })

  it('shows titles on by default, save disabled until changed', async () => {
    const w = await mountPanel()
    expect(w.get('[data-testid="party-titles-toggle"]').attributes('aria-checked')).toBe('true')
    expect(w.get('[data-testid="party-titles-save"]').attributes('disabled')).toBeDefined()
    expect(w.find('[data-testid="party-titles-reset"]').exists()).toBe(false)
  })

  it('saves the switch with a reason and applies it to names', async () => {
    const w = await mountPanel()
    await w.get('[data-testid="party-titles-toggle"]').trigger('click')
    getEffective.mockResolvedValue(knob(false, 'tenant', 'custom'))
    await w.get('[data-testid="party-titles-save"]').trigger('click')
    await flushPromises()
    expect(setKnobs).toHaveBeenCalledWith([{ key: 'localization.party_titles', value: false }], 'Agency asked')
    const { partyTitlesShown } = await import('@/utils/partyName')
    expect(partyTitlesShown.value).toBe(false)
    expect(w.find('[data-testid="party-titles-saved"]').exists()).toBe(true)
  })

  it('saves nothing when the reason is dismissed', async () => {
    requestChangeReason.mockResolvedValue(null)
    const w = await mountPanel()
    await w.get('[data-testid="party-titles-toggle"]').trigger('click')
    await w.get('[data-testid="party-titles-save"]').trigger('click')
    await flushPromises()
    expect(setKnobs).not.toHaveBeenCalled()
  })

  it('mentions the country choice and resets an agency override to null', async () => {
    getEffective.mockResolvedValue(knob(false, 'country'))
    let w = await mountPanel()
    expect(w.find('[data-testid="party-titles-country"]').exists()).toBe(true)
    getEffective.mockResolvedValue(knob(false, 'tenant', 'custom'))
    w = await mountPanel()
    await w.get('[data-testid="party-titles-reset"]').trigger('click')
    await flushPromises()
    expect(setKnobs).toHaveBeenCalledWith([{ key: 'localization.party_titles', value: null }], 'Agency asked')
  })
})
