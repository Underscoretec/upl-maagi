import { describe, it, expect, vi } from 'vitest'
import { createI18n } from 'vue-i18n'
import { flushPromises, mount } from '@vue/test-utils'
import en from '@/locales/enhanced/en/ownerStatements.json'

const api = vi.hoisted(() => ({ getEffective: vi.fn(), setKnob: vi.fn() }))
vi.mock('@/services/configApi', () => ({ configApi: api }))
vi.mock('@/composables/useChangeReason', () => ({ requestChangeReason: vi.fn().mockResolvedValue('monthly review') }))

import ConfigOwnerReviewRulesPanel from '../ConfigOwnerReviewRulesPanel.vue'

describe('ConfigOwnerReviewRulesPanel', () => {
  it('loads the saved rules and saves a change, turning the net change rule off as 0', async () => {
    api.getEffective.mockResolvedValue({
      knobs: [{ key: 'statements.owner.review_rules', value: { owner_owes_agency: true, net_change_percent: 25, held_or_adjusted: false, no_rent: false, always: false } }],
    })
    api.setKnob.mockResolvedValue(undefined)
    const w = mount(ConfigOwnerReviewRulesPanel, {
      global: { plugins: [createI18n({ legacy: false, locale: 'en', messages: { en: { ownerStatements: en } } })] },
    })
    await flushPromises()
    expect((w.find('[data-testid="rr-change-percent"]').element as HTMLInputElement).value).toBe('25')
    expect(w.find('[data-testid="rr-save"]').attributes('disabled')).toBeDefined()

    await w.find('#rr-change').setValue(false)
    await w.find('[data-testid="rr-always"]').setValue(true)
    await w.find('[data-testid="rr-save"]').trigger('click')
    await flushPromises()
    expect(api.setKnob).toHaveBeenCalledWith('statements.owner.review_rules', {
      owner_owes_agency: true, net_change_percent: 0, held_or_adjusted: false, no_rent: false, always: true,
    }, 'monthly review')
  })
})
