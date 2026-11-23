import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import en from '@/locales/enhanced/en/leaseApprovals.json'

const requestChangeReason = vi.fn()
vi.mock('@/composables/useChangeReason', () => ({ requestChangeReason: (...a: unknown[]) => requestChangeReason(...a) }))
const getEffective = vi.fn()
const setKnob = vi.fn()
vi.mock('@/services/configApi', () => ({ configApi: { getEffective: (...a: unknown[]) => getEffective(...a), setKnob: (...a: unknown[]) => setKnob(...a) } }))

const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { leaseApprovals: en } } })

async function mountPanel() {
  const { default: Panel } = await import('../ConfigApprovalsPanel.vue')
  const w = mount(Panel, { global: { plugins: [i18n] } })
  await flushPromises()
  return w
}

describe('ConfigApprovalsPanel', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    getEffective.mockResolvedValue({ knobs: [{ key: 'approvals.lease_terms.mode', value: 'any_change' }] })
    requestChangeReason.mockResolvedValue('Agency policy review')
    setKnob.mockResolvedValue(undefined)
  })

  it('shows the current mode and keeps save disabled until changed', async () => {
    const w = await mountPanel()
    expect((w.get('[data-testid="cfg-approvals-mode-any_change"]').element as HTMLInputElement).checked).toBe(true)
    expect(w.text()).toContain('Require agency-owner approval (default)')
    expect(w.get('[data-testid="cfg-approvals-save"]').attributes('disabled')).toBeDefined()
  })

  it('saves the change with a reason', async () => {
    const w = await mountPanel()
    await w.get('[data-testid="cfg-approvals-mode-off"]').setValue(true)
    await w.get('[data-testid="cfg-approvals-save"]').trigger('click')
    await flushPromises()
    expect(requestChangeReason).toHaveBeenCalled()
    expect(setKnob).toHaveBeenCalledWith('approvals.lease_terms.mode', 'off', 'Agency policy review')
    expect(w.find('[data-testid="cfg-approvals-saved"]').exists()).toBe(true)
  })

  it('does not write when the reason dialog is cancelled', async () => {
    requestChangeReason.mockResolvedValue(null)
    const w = await mountPanel()
    await w.get('[data-testid="cfg-approvals-mode-off"]').setValue(true)
    await w.get('[data-testid="cfg-approvals-save"]').trigger('click')
    await flushPromises()
    expect(setKnob).not.toHaveBeenCalled()
  })
})
