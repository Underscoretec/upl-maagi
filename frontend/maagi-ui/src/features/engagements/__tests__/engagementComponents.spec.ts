import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { defineComponent, h, ref } from 'vue'
import en from '@/locales/enhanced/en/engagements.json'
import CommissionEditor from '../components/CommissionEditor.vue'
import ActivationNotice from '../components/ActivationNotice.vue'
import { emptyCommissionForm, type CommissionFormState } from '../engagementCommission'
import type { Engagement } from '@/types/engagement'

const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { engagements: en, common: { loading: 'Loading' } } } })

function tieredForm(mode: 'flat_by_band' | 'progressive'): CommissionFormState {
  return {
    ...emptyCommissionForm('rental'),
    type: 'tiered',
    mode,
    tiers: [
      { up_to: 500000, rate: 8 },
      { up_to: null, rate: 5 }
    ]
  }
}

function mountEditor(form: CommissionFormState, props: Record<string, unknown> = {}) {
  const Host = defineComponent({
    setup() {
      const model = ref(form)
      return () => h(CommissionEditor, { modelValue: model.value, 'onUpdate:modelValue': (v: CommissionFormState) => (model.value = v), service: 'rental', ...props })
    }
  })
  return mount(Host, { global: { plugins: [i18n] } })
}

describe('CommissionEditor', () => {
  it('shows the worked example for flat-by-band on 750 000', () => {
    const w = mountEditor(tieredForm('flat_by_band'))
    expect(w.get('[data-testid="example-result"]').text().replace(/\s/g, '')).toContain('37500')
  })

  it('shows the worked example for progressive on 750 000', () => {
    const w = mountEditor(tieredForm('progressive'))
    expect(w.get('[data-testid="example-result"]').text().replace(/\s/g, '')).toContain('52500')
  })

  it('generates the tier labels from the limits and only asks for upper limits', () => {
    const w = mountEditor(tieredForm('flat_by_band'))
    expect(w.text().replace(/\s/g, ' ')).toMatch(/Above .*500.*000/)
    expect(w.findAll('input[id^="tier-limit-"]')).toHaveLength(1) // the last band has no limit input
  })

  it('adds a tier before the open-ended one and removes it again', async () => {
    const w = mountEditor(tieredForm('flat_by_band'))
    const add = w.findAll('button').find(b => b.text().includes('Add tier'))!
    await add.trigger('click')
    expect(w.findAll('input[id^="tier-rate-"]')).toHaveLength(3)
    expect(w.findAll('input[id^="tier-limit-"]')).toHaveLength(2)
    await w.get('button[aria-label="Remove tier 2"]').trigger('click')
    expect(w.findAll('input[id^="tier-rate-"]')).toHaveLength(2)
  })

  it('offers only a fixed yearly fee for tax and no worked example', () => {
    const form = { ...emptyCommissionForm('tax'), amount: 75000 }
    const w = mountEditor(form, { service: 'tax' })
    expect(w.find('input[name="commission-type"]').exists()).toBe(false)
    expect(w.find('#commission-amount').exists()).toBe(true)
    expect(w.find('[data-testid="worked-example"]').exists()).toBe(false)
  })

  it('shows an imported percent tax engagement read-only with a way to switch', async () => {
    const form = { ...emptyCommissionForm('tax'), type: 'percent' as const, rate: 5 }
    const w = mountEditor(form, { service: 'tax' })
    expect(w.get('[data-testid="tax-imported-percent"]').text()).toContain('no yearly fee charged')
    await w.get('[data-testid="tax-imported-percent"] button').trigger('click')
    expect(w.find('#commission-amount').exists()).toBe(true)
  })

  it('lists the active leases with their commission', () => {
    const form = { ...emptyCommissionForm('rental'), type: 'percent' as const, rate: 10 }
    const w = mountEditor(form, { leases: [{ id: 'l1', label: 'A1 · Awa', rent: 300000 }] })
    const text = w.get('[data-testid="worked-example"]').text().replace(/\s/g, '')
    expect(text).toContain('A1·Awa')
    expect(text).toContain('30000')
  })
})

describe('ActivationNotice', () => {
  const replaces = { id: 'a1', reference: 'ENG-0248' } as Engagement

  it('informs about a scheduled handover', () => {
    const w = mount(ActivationNotice, {
      props: { decision: { kind: 'schedule_handover', replaces, endsOn: '2026-11-30', startDay: '2026-12-01' } },
      global: { plugins: [i18n] }
    })
    expect(w.text()).toContain('ENG-0248 will end on')
    expect(w.text()).toContain('Current leases move to it.')
  })

  it('asks to confirm replacing now, only after the first press', async () => {
    const decision = { kind: 'replace_confirm', replaces, endsOn: '2026-11-26', startDay: '2026-11-27' } as const
    const idle = mount(ActivationNotice, { props: { decision, confirming: false }, global: { plugins: [i18n] } })
    expect(idle.text()).toContain('Replace ENG-0248 now?')
    expect(idle.find('[data-testid="confirm-replace"]').exists()).toBe(false)

    const asking = mount(ActivationNotice, { props: { decision, confirming: true }, global: { plugins: [i18n] } })
    await asking.get('[data-testid="confirm-replace"]').trigger('click')
    expect(asking.emitted('confirm')).toHaveLength(1)
  })

  it('renders nothing without a handover', () => {
    const w = mount(ActivationNotice, {
      props: { decision: { kind: 'activate', startDay: '2026-11-27' } },
      global: { plugins: [i18n] }
    })
    expect(w.find('[data-testid="activation-notice"]').exists()).toBe(false)
  })
})
