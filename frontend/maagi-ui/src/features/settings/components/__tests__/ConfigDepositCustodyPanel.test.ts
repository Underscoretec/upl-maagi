import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import en from '@/locales/enhanced/en/leases.json'
import fr from '@/locales/enhanced/fr/leases.json'

const requestChangeReason = vi.fn()
vi.mock('@/composables/useChangeReason', () => ({ requestChangeReason: (...a: unknown[]) => requestChangeReason(...a) }))
const getEffective = vi.fn()
const setKnob = vi.fn()
vi.mock('@/services/configApi', () => ({ configApi: { getEffective: (...a: unknown[]) => getEffective(...a), setKnob: (...a: unknown[]) => setKnob(...a) } }))

const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { leases: en } } })
const KEY = 'leasing.deposit_custody_default'

async function mountPanel() {
  const { default: Panel } = await import('../ConfigDepositCustodyPanel.vue')
  const w = mount(Panel, { global: { plugins: [i18n] } })
  await flushPromises()
  return w
}

describe('ConfigDepositCustodyPanel', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    getEffective.mockResolvedValue({ knobs: [{ key: KEY, value: 'held_by_owner', level: 'country' }] })
    requestChangeReason.mockResolvedValue('Our agency keeps deposits')
    setKnob.mockResolvedValue(undefined)
  })

  it("shows the country's default and says where it comes from", async () => {
    const w = await mountPanel()
    expect((w.get('[data-testid="cfg-deposit-custody-held_by_owner"]').element as HTMLInputElement).checked).toBe(true)
    expect(w.find('[data-testid="cfg-deposit-custody-country"]').exists()).toBe(true)
    expect(w.get('[data-testid="cfg-deposit-custody-save"]').attributes('disabled')).toBeDefined()
  })

  it("saves the agency's own choice with a reason", async () => {
    const w = await mountPanel()
    await w.get('[data-testid="cfg-deposit-custody-held_by_agency"]').setValue(true)
    await w.get('[data-testid="cfg-deposit-custody-save"]').trigger('click')
    await flushPromises()
    expect(setKnob).toHaveBeenCalledWith(KEY, 'held_by_agency', 'Our agency keeps deposits')
    expect(w.find('[data-testid="cfg-deposit-custody-country"]').exists()).toBe(false)
  })

  it('has the wording in French too', () => {
    const s = (fr as Record<string, any>).depositCustodySettings
    expect(s.title).toBeTruthy()
    expect(s.help.held_by_owner).toBeTruthy()
    expect(s.fromCountry).toBeTruthy()
  })
})
