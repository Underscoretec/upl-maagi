import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import en from '@/locales/enhanced/en/accounts.json'
import fr from '@/locales/enhanced/fr/accounts.json'
import AgencyCashFlowPanel from '../AgencyCashFlowPanel.vue'
import type { AgencyCashFlow } from '@/types/account'

vi.mock('@/utils/currency', () => ({
  formatMoney: (m: { amount: number; currency: string }) => `${m.currency} ${m.amount}`,
  getDefaultCurrency: () => 'XOF'
}))

const xof = (amount: number) => ({ amount, currency: 'XOF' })

const flow: AgencyCashFlow = {
  openingCash: xof(0),
  moneyIn: xof(619764750),
  moneyOut: xof(411211961),
  closingCash: xof(208552789),
  inLines: [
    { category: 'trust_cash_in', amount: xof(504864550) },
    { category: 'overpayment_cash_held', amount: xof(114900200) }
  ],
  outLines: [
    { category: 'owner_period_payout', amount: xof(411211961) },
    { category: 'some_new_category', amount: xof(0) }
  ]
}

function mountPanel(cashFlow: AgencyCashFlow | null, locale = 'en') {
  const i18n = createI18n({ legacy: false, locale, messages: { en: { accounts: en }, fr: { accounts: fr } } })
  return mount(AgencyCashFlowPanel, {
    props: { cashFlow, periodStart: '2026-01-01', periodEnd: '2026-08-31' },
    global: { plugins: [i18n] }
  })
}

describe('AgencyCashFlowPanel', () => {
  it('lists money in and out by category with their totals', () => {
    const w = mountPanel(flow)
    const moneyIn = w.find('[data-testid="cash-flow-in"]').text()
    expect(moneyIn).toContain('Rent and charges collected')
    expect(moneyIn).toContain('XOF 504864550')
    expect(moneyIn).toContain('Prepayments and overpayments')
    expect(moneyIn).toContain('+XOF 619764750')
    const moneyOut = w.find('[data-testid="cash-flow-out"]').text()
    expect(moneyOut).toContain('Paid out to owners')
    expect(moneyOut).toContain('−XOF 411211961')
  })

  it('falls back to the category name when it has no label', () => {
    expect(mountPanel(flow).find('[data-testid="cash-flow-out"]').text()).toContain('some new category')
  })

  it('reconciles opening cash, money in and out to the closing cash', () => {
    const w = mountPanel(flow)
    const rec = w.find('[data-testid="cash-flow-reconciliation"]').text()
    expect(rec).toContain('XOF 0')
    expect(w.find('[data-testid="cash-flow-closing"]').text()).toBe('XOF 208552789')
  })

  it('says so when a side has no movement', () => {
    const w = mountPanel({ ...flow, outLines: [], moneyOut: xof(0) })
    expect(w.find('[data-testid="cash-flow-out"]').text()).toContain('None in this period')
  })

  it('renders nothing before the summary loads', () => {
    expect(mountPanel(null).find('[data-testid="agency-cash-flow"]').exists()).toBe(false)
  })

  it('shows French labels', () => {
    const w = mountPanel(flow, 'fr')
    expect(w.text()).toContain("Entrées et sorties d'argent")
    expect(w.text()).toContain('Reversements aux propriétaires')
  })
})
