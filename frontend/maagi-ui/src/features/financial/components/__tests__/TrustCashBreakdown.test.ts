import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import en from '@/locales/enhanced/en/accounts.json'
import TrustCashBreakdown from '../TrustCashBreakdown.vue'
import type { AgencyTrustBreakdown } from '@/types/account'

vi.mock('@/utils/currency', () => ({
  formatMoney: (m: { amount: number; currency: string }) => `${m.currency} ${m.amount}`,
  getDefaultCurrency: () => 'XOF'
}))

const xof = (amount: number) => ({ amount, currency: 'XOF' })

// KCRA dev after the Jan–Aug import.
const breakdown: AgencyTrustBreakdown = {
  collected: xof(619764750),
  paidToOwners: xof(411211961),
  otherPaidOut: xof(0),
  ownersInCredit: xof(174191612),
  ownersOwing: xof(-32812965),
  agencyEarnings: xof(53881268),
  renterCredit: xof(12553000),
  depositsHeld: xof(6350000),
  otherHeld: xof(0),
  ownerOpeningBalances: xof(5610126),
  lentToOwners: xof(0),
  underReview: xof(0),
  unexplained: xof(0)
}

function mountCard(b?: AgencyTrustBreakdown, cash = 208552789) {
  const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { accounts: en } } })
  return mount(TrustCashBreakdown, { props: { trustCash: xof(cash), breakdown: b }, global: { plugins: [i18n] } })
}

describe('TrustCashBreakdown', () => {
  it('shows where the cash came from', () => {
    const text = mountCard(breakdown).find('[data-testid="trust-came-from"]').text()
    expect(text).toContain('Received from renters')
    expect(text).toContain('XOF 619764750')
    expect(text).toContain('Paid out to owners')
    expect(text).toContain('−XOF 411211961')
    expect(text).toContain('= Trust cash held')
  })

  it('shows who it is held for, with owner opening balances taken out', () => {
    const w = mountCard(breakdown)
    expect(w.find('[data-testid="trust-row-ownersInCredit"]').text()).toContain('XOF 174191612')
    expect(w.find('[data-testid="trust-row-ownersOwing"]').text()).toContain('−XOF 32812965')
    expect(w.find('[data-testid="trust-row-ownerOpeningBalances"]').text()).toContain('−XOF 5610126')
    expect(w.find('[data-testid="trust-row-depositsHeld"]').text()).toContain('XOF 6350000')
  })

  it('leaves out lines that are zero and usually absent', () => {
    const w = mountCard(breakdown)
    expect(w.find('[data-testid="trust-row-otherPaidOut"]').exists()).toBe(false)
    expect(w.find('[data-testid="trust-row-otherHeld"]').exists()).toBe(false)
    expect(w.find('[data-testid="trust-row-unexplained"]').exists()).toBe(false)
    expect(w.find('[data-testid="trust-row-lentToOwners"]').exists()).toBe(false)
    expect(w.find('[data-testid="trust-row-underReview"]').exists()).toBe(false)
  })

  it('shows advances to owners and lines under review as negative rows in the held-for group', () => {
    const w = mountCard({ ...breakdown, lentToOwners: xof(3000000), underReview: xof(450000) })
    const held = w.find('[data-testid="trust-held-for"]')
    expect(held.find('[data-testid="trust-row-lentToOwners"]').text()).toContain('Lent to owners (advances)')
    expect(held.find('[data-testid="trust-row-lentToOwners"]').text()).toContain('−XOF 3000000')
    expect(held.find('[data-testid="trust-row-underReview"]').text()).toContain('Paid, under review')
    expect(held.find('[data-testid="trust-row-underReview"]').text()).toContain('−XOF 450000')
  })

  it('has French labels for the new rows', async () => {
    const fr = (await import('@/locales/enhanced/fr/accounts.json')).default
    expect(fr.trustBreakdown.lentToOwners).toBe('Prêté aux propriétaires (avances)')
    expect(fr.trustBreakdown.underReview).toBe('Payé, à revoir')
  })

  it('shows a difference when the ledger does not balance', () => {
    const w = mountCard({ ...breakdown, unexplained: xof(100) })
    expect(w.find('[data-testid="trust-row-unexplained"]').text()).toContain('Difference to investigate')
  })

  it('shows only the total without a breakdown, and warns when negative', () => {
    const w = mountCard(undefined, -5)
    expect(w.find('[data-testid="trust-breakdown"]').exists()).toBe(false)
    expect(w.text()).toContain('More disbursed than collected')
  })
})
