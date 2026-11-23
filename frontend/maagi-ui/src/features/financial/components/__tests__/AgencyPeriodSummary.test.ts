/**
 * P2 — AgencyPeriodSummary.vue unit tests
 *
 * Covers:
 *   1. Three cards render with mock data
 *   2. Colour hints correct for positive / negative / zero net position
 *   3. Period range sub-line renders
 *   4. Locale switch: labels change to French
 */

import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import AgencyPeriodSummary from '../AgencyPeriodSummary.vue'
import type { AgencyPeriodSummary as AgencyPeriodSummaryType } from '@/types/account'

// ── Currency mock ────────────────────────────────────────────────────────────
vi.mock('@/utils/currency', () => ({
  formatMoney: (m: { amount: number; currency: string }) =>
    `${m.currency} ${m.amount.toLocaleString()}`,
  getDefaultCurrency: () => 'XOF',
}))

// ── i18n setup ───────────────────────────────────────────────────────────────
const messages = {
  en: {
    accounts: {
      agencySummary: {
        commissionEarned: 'Commission earned',
        feesEarned: 'Fees earned',
        operatingOutflow: 'Operating outflow',
        netPosition: 'Net position',
        monthToDate: 'Month to date',
        period: 'Period',
        periodRange: '{from} → {to}',
      },
    },
  },
  fr: {
    accounts: {
      agencySummary: {
        commissionEarned: 'Commission perçue',
        feesEarned: 'Frais perçus',
        operatingOutflow: 'Sortie opérationnelle',
        netPosition: 'Position nette',
        monthToDate: 'Mois à ce jour',
        period: 'Période',
        periodRange: '{from} → {to}',
      },
    },
  },
}

function makeI18n(locale = 'en') {
  return createI18n({ legacy: false, locale, messages })
}

// ── Sample data ──────────────────────────────────────────────────────────────
const positiveSummary: AgencyPeriodSummaryType = {
  commissionEarned: { amount: 800000, currency: 'XOF' },
  feesEarned: { amount: 50000, currency: 'XOF' },
  operatingOutflow: { amount: 150000, currency: 'XOF' },
  netPosition: { amount: 700000, currency: 'XOF' },
  periodStart: '2026-05-01',
  periodEnd: '2026-05-22',
}

const negativeSummary: AgencyPeriodSummaryType = {
  commissionEarned: { amount: 50000, currency: 'XOF' },
  feesEarned: { amount: 0, currency: 'XOF' },
  operatingOutflow: { amount: 200000, currency: 'XOF' },
  netPosition: { amount: -150000, currency: 'XOF' },
  periodStart: '2026-05-01',
  periodEnd: '2026-05-22',
}

const zeroSummary: AgencyPeriodSummaryType = {
  commissionEarned: { amount: 0, currency: 'XOF' },
  feesEarned: { amount: 0, currency: 'XOF' },
  operatingOutflow: { amount: 0, currency: 'XOF' },
  netPosition: { amount: 0, currency: 'XOF' },
  periodStart: '2026-05-01',
  periodEnd: '2026-05-22',
}

// ── Tests ────────────────────────────────────────────────────────────────────

describe('AgencyPeriodSummary', () => {
  it('renders four cards with mock data', () => {
    const wrapper = mount(AgencyPeriodSummary, {
      props: { summary: positiveSummary },
      global: { plugins: [makeI18n()] },
    })

    expect(wrapper.find('[data-testid="card-commission-earned"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="card-fees-earned"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="card-operating-outflow"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="card-net-position"]').exists()).toBe(true)
  })

  it('displays formatted money values for each card', () => {
    const wrapper = mount(AgencyPeriodSummary, {
      props: { summary: positiveSummary },
      global: { plugins: [makeI18n()] },
    })

    expect(wrapper.find('[data-testid="value-commission-earned"]').text()).toContain('800')
    expect(wrapper.find('[data-testid="value-fees-earned"]').text()).toContain('50')
    expect(wrapper.find('[data-testid="value-operating-outflow"]').text()).toContain('150')
    expect(wrapper.find('[data-testid="value-net-position"]').text()).toContain('700')
  })

  it('applies green colour to net-position card when net > 0', () => {
    const wrapper = mount(AgencyPeriodSummary, {
      props: { summary: positiveSummary },
      global: { plugins: [makeI18n()] },
    })

    const netCard = wrapper.find('[data-testid="card-net-position"]')
    expect(netCard.classes()).toContain('border-green-200')
    expect(netCard.classes()).toContain('bg-green-50')
  })

  it('applies red colour to net-position card when net < 0', () => {
    const wrapper = mount(AgencyPeriodSummary, {
      props: { summary: negativeSummary },
      global: { plugins: [makeI18n()] },
    })

    const netCard = wrapper.find('[data-testid="card-net-position"]')
    expect(netCard.classes()).toContain('border-red-200')
    expect(netCard.classes()).toContain('bg-red-50')
  })

  it('applies neutral colour to net-position card when net = 0', () => {
    const wrapper = mount(AgencyPeriodSummary, {
      props: { summary: zeroSummary },
      global: { plugins: [makeI18n()] },
    })

    const netCard = wrapper.find('[data-testid="card-net-position"]')
    expect(netCard.classes()).toContain('border-gray-200')
    expect(netCard.classes()).not.toContain('border-red-200')
    expect(netCard.classes()).not.toContain('border-green-200')
  })

  it('renders the period range sub-line', () => {
    const wrapper = mount(AgencyPeriodSummary, {
      props: { summary: positiveSummary },
      global: { plugins: [makeI18n()] },
    })

    const range = wrapper.find('[data-testid="period-range"]')
    expect(range.exists()).toBe(true)
    expect(range.text()).toContain('2026-05-01')
    expect(range.text()).toContain('2026-05-22')
  })

  it('does not render period sub-line when summary is null', () => {
    const wrapper = mount(AgencyPeriodSummary, {
      props: { summary: null },
      global: { plugins: [makeI18n()] },
    })

    const range = wrapper.find('[data-testid="period-range"]')
    expect(range.exists()).toBe(false)
  })

  it('renders French labels when locale is fr', () => {
    const wrapper = mount(AgencyPeriodSummary, {
      props: { summary: positiveSummary },
      global: { plugins: [makeI18n('fr')] },
    })

    expect(wrapper.find('[data-testid="card-commission-earned"]').text()).toContain('Commission perçue')
    expect(wrapper.find('[data-testid="card-operating-outflow"]').text()).toContain('Sortie opérationnelle')
    expect(wrapper.find('[data-testid="card-net-position"]').text()).toContain('Position nette')
  })

  it('renders English labels when locale is en', () => {
    const wrapper = mount(AgencyPeriodSummary, {
      props: { summary: positiveSummary },
      global: { plugins: [makeI18n('en')] },
    })

    expect(wrapper.find('[data-testid="card-commission-earned"]').text()).toContain('Commission earned')
    expect(wrapper.find('[data-testid="card-operating-outflow"]').text()).toContain('Operating outflow')
    expect(wrapper.find('[data-testid="card-net-position"]').text()).toContain('Net position')
  })

  it('labels the period sub-line "Month to date" by default (#1172)', () => {
    const wrapper = mount(AgencyPeriodSummary, {
      props: { summary: positiveSummary },
      global: { plugins: [makeI18n()] },
    })

    const range = wrapper.find('[data-testid="period-range"]').text()
    expect(range).toContain('Month to date')
    expect(range).not.toContain('Period —')
  })

  it('labels the period sub-line "Period" when a custom range is active (#1172)', () => {
    const wrapper = mount(AgencyPeriodSummary, {
      props: { summary: positiveSummary, isCustomPeriod: true },
      global: { plugins: [makeI18n()] },
    })

    const range = wrapper.find('[data-testid="period-range"]').text()
    expect(range).toContain('Period')
    expect(range).not.toContain('Month to date')
  })
})
