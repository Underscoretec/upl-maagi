import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { createI18n } from 'vue-i18n'
import en from '@/locales/enhanced/en/engagements.json'
import EngagementDetailSections from '../components/EngagementDetailSections.vue'
import type { Engagement } from '@/types/engagement'
import type { CommissionRule } from '@/services/commissionRuleApi'

const i18n = createI18n({ legacy: false, locale: 'en', missingWarn: false, messages: { en: { engagements: en, common: { loading: 'Loading' } } } })
const stubs = { 'router-link': { template: '<a><slot /></a>' } }

function mountSections(props: Record<string, unknown>) {
  return mount(EngagementDetailSections, {
    props: { today: '2026-11-27', ...props } as never,
    global: { plugins: [createPinia(), i18n], stubs }
  })
}

const base = {
  id: 'e1', reference: 'ENG-0248', engagement_type: 'rental', status: 'active', property_id: 'p1',
  start_date: '2026-01-01T00:00:00Z', commission_type: 'percent', commission_rate: 10,
  created_at: '2026-11-22T10:00:00Z', updated_at: '2026-11-23T10:00:00Z'
} as Engagement

const rule = (o: Partial<CommissionRule>) =>
  ({ id: 'r', kind: 'management', calcType: 'percentage', ratePercent: 8, basis: 'monthly_rent', trigger: 'per_period', createdAt: '', updatedAt: '', version: 0, scope: 'engagement', ...o }) as CommissionRule

describe('EngagementDetailSections', () => {
  it('lists the commission history newest first, with "since the start" for open beginnings', () => {
    const w = mountSections({
      engagement: base,
      rules: [
        rule({ id: 'old', ratePercent: 8, effectiveTo: '2026-06-30T00:00:00Z' }),
        rule({ id: 'new', ratePercent: 10, effectiveFrom: '2026-07-01T00:00:00Z' })
      ]
    })
    const terms = w.findAll('[data-testid="history-terms"]').map(x => x.text())
    expect(terms).toEqual(['10% of rent collected', '8% of rent collected'])
    const periods = w.findAll('[data-testid="history-period"]').map(x => x.text())
    expect(periods[0]).toContain('open-ended')
    expect(periods[1]).toContain('since the start')
    expect(w.get('[data-testid="current-terms"]').text()).toBe('10% of rent collected')
  })

  it('shows leases count, total rent and estimated commission, excluding leases with their own rate', () => {
    const w = mountSections({
      engagement: base,
      leases: [{ id: 'a', label: 'A1 · Awa', rent: 300000 }, { id: 'b', label: 'B2 · Kofi', rent: 500000 }],
      leaseOverrides: 1,
      ownRateLeaseIds: ['b']
    })
    const clean = (sel: string) => w.get(sel).text().replace(/\s/g, '')
    expect(w.get('[data-testid="lease-count"]').text()).toBe('2 active leases')
    expect(clean('[data-testid="lease-total"]')).toContain('800000')
    expect(clean('[data-testid="lease-estimate"]')).toContain('30000')
    expect(w.get('[data-testid="lease-overrides"]').text()).toContain('1 lease keeps its own commission rate')
  })

  it('hides the leases section for non-rental mandates', () => {
    const w = mountSections({ engagement: { ...base, engagement_type: 'sales' } })
    expect(w.find('[data-testid="section-leases"]').exists()).toBe(false)
  })

  it('prorates the yearly fee of a fixed tax mandate and says when it is charged', () => {
    const w = mountSections({
      engagement: { ...base, engagement_type: 'tax', commission_type: 'fixed', commission_amount: 36500, start_date: '2026-07-01T00:00:00Z' }
    })
    expect(w.get('[data-testid="yearly-fee-amount"]').text().replace(/\s/g, '')).toContain('18400')
    expect(w.get('[data-testid="yearly-fee-detail"]').text()).toContain('184 of 365 days')
    expect(w.get('[data-testid="yearly-fee-charged"]').text()).toContain('Charged on')
  })

  it('explains that a percentage tax mandate charges no yearly fee', () => {
    const w = mountSections({ engagement: { ...base, engagement_type: 'tax', commission_type: 'percent', commission_rate: undefined } })
    expect(w.get('[data-testid="tax-percent-note"]').text()).toContain('No yearly fee is charged')
    expect(w.find('[data-testid="yearly-fee-amount"]').exists()).toBe(false)
  })

  it('lists the other mandates with the handover line of a scheduled one', () => {
    const scheduled = { ...base, id: 'e2', reference: 'ENG-0300', status: 'scheduled', start_date: '2026-12-01T00:00:00Z' } as Engagement
    const w = mountSections({
      engagement: scheduled,
      siblings: [base, scheduled, { ...base, id: 'e3', reference: 'ENG-0100', status: 'closed', end_date: '2025-12-31T00:00:00Z' }]
    })
    expect(w.find('[data-testid="other-e2"]').exists()).toBe(false)
    expect(w.get('[data-testid="other-e1"]').text()).toContain('ENG-0248')
    expect(w.get('[data-testid="other-e3"]').text()).toContain('Closed')

    const w2 = mountSections({ engagement: base, siblings: [base, scheduled] })
    const line = w2.get('[data-testid="handover-line"]').text()
    expect(line).toContain('Starts on')
    expect(line).toContain('ENG-0248 ends on')
    expect(line).toContain('30')
  })

  it('ends with a muted created / last change footnote only', () => {
    const w = mountSections({ engagement: base })
    expect(w.get('[data-testid="footnote"]').text()).toMatch(/^Created .* · last change /)
    expect(w.text()).not.toContain('Additional Information')
  })
})
