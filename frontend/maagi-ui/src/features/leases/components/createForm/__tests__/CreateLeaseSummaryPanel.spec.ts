import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import en from '@/locales/enhanced/en/leases.json'
import CreateLeaseSummaryPanel from '../CreateLeaseSummaryPanel.vue'

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  messages: { en: { leases: en, common: { cancel: 'Cancel', save: 'Save' } } },
})

const hint = { required: false, count: 0, differences: [], changed: { rent: false, deposit: false, advance: false, commission: false }, feeOverrideCodes: [] }
const preview = {
  totalMinor: 644500,
  feeRules: [
    { code: 'agency_fee', kind: 'percent_of_base', base: 'monthly_rent' },
    { code: 'application_fee', kind: 'percent_of_monthly_rent' },
  ],
  lines: [
    { code: 'prepaid_rent', description: 'Advance rent', kind: 'prepaid_rent', quantity: 2, unitPriceMinor: 120000, totalMinor: 240000 },
    { code: 'security_deposit', description: 'Deposit', kind: 'deposit', quantity: 2, unitPriceMinor: 120000, totalMinor: 240000 },
    { code: 'agency_fee', description: 'Agency fee', kind: 'fee', quantity: 1, unitPriceMinor: 120000, totalMinor: 120000 },
    { code: 'application_fee', description: 'File fee', kind: 'fee', quantity: 1, unitPriceMinor: 12000, totalMinor: 12000 },
    { code: 'stamp_duty', description: 'Stamp duty', kind: 'fee', quantity: 15, unitPriceMinor: 500, totalMinor: 7500 },
    { code: 'registration_fee', description: 'Registration', kind: 'fee', quantity: 1, unitPriceMinor: 0, totalMinor: 0 },
  ],
}

function mountPanel(extra: Record<string, unknown> = {}) {
  return mount(CreateLeaseSummaryPanel, {
    props: {
      mode: 'prospect',
      currency: 'XOF',
      rent: 120000,
      recurringRows: [],
      timeline: [{ key: 'firstRent', date: '2027-02-01' }],
      hint,
      preview,
      billedPerPeriod: 120000,
      graceDays: 5,
      startDate: '2027-01-01',
      ...extra,
    } as never,
    global: { plugins: [i18n] },
  })
}

describe('CreateLeaseSummaryPanel (prospect)', () => {
  it('explains each line with a muted subtitle and highlights the total', () => {
    const w = mountPanel()
    const lines = w.findAll('[data-testid="proforma-line"]')
    expect(lines).toHaveLength(6)
    const text = (i: number) => lines[i].text()
    expect(text(0)).toContain('Advance rent (2 months)')
    expect(text(1)).toContain('Security deposit (2 months)')
    expect(text(2)).toContain('1 × rent')
    expect(text(3)).toContain('10% of rent')
    expect(text(4)).toContain('15 pages')
    expect(text(5)).toContain('(calculated by rules)')
    expect(w.get('[data-testid="proforma-total"]').text()).toContain('644')
  })

  it('shows a waived advance explicitly', () => {
    const w = mountPanel({ advanceMonths: 0 })
    expect(w.get('[data-testid="line-waived"]').text()).toBe('Waived')
  })

  it('shows the payment timeline with a grace-period note', () => {
    const w = mountPanel()
    expect(w.get('[data-testid="timeline-signature"]').text()).toContain('At signature')
    expect(w.get('[data-testid="timeline-recurring"]').text()).toContain('Next payment')
    expect(w.get('[data-testid="grace-note"]').text()).toContain('5 days')
  })

  it('lists the server approval diff, falling back to the client hint', () => {
    const server = mountPanel({
      serverApproval: {
        required: true,
        mode: 'any_change',
        diff: [{ section: 'first_payment', code: 'security_deposit', label: 'Caution', default: 240000, proposed: 360000 }],
      },
    })
    const box = server.get('[data-testid="approval-box"]')
    expect(box.attributes('data-source')).toBe('server')
    expect(box.text()).toContain('Agency-owner approval required')
    expect(server.get('[data-testid="approval-diff"]').text()).toContain('Caution')

    const client = mountPanel({
      hint: { ...hint, required: true, count: 1, differences: [{ key: 'rent' }] },
    })
    expect(client.get('[data-testid="approval-box"]').attributes('data-source')).toBe('client')
    expect(client.get('[data-testid="approval-diff"]').text()).toContain('Rent differs from listing')
  })
})

describe('CreateLeaseSummaryPanel withdraw', () => {
  it('is offered only once the proforma was sent, and emits after confirmation', async () => {
    expect(mountPanel({ status: 'draft' }).find('[data-testid="withdraw"]').exists()).toBe(false)

    const w = mountPanel({ status: 'issued', version: 2 })
    await w.get('[data-testid="withdraw-open"]').trigger('click')
    expect(w.text()).toContain('v2')
    expect(w.emitted('withdraw')).toBeUndefined()
    await w.get('[data-testid="withdraw-confirm"]').trigger('click')
    expect(w.emitted('withdraw')).toHaveLength(1)
  })
})
