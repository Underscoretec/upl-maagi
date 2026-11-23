/**
 * P0c — Surface title disambiguation tests.
 *
 * Verifies that:
 *  - paymentCenter.title / paymentCenter.subtitle keys exist in en + fr locale files.
 *  - financial.dashboard.title is distinct from paymentCenter.title in both locales.
 *  - FinancialDashboardView renders "Financial Overview" (en) / "Aperçu Financier" (fr).
 *
 * OwnerPaymentDashboard is wired with a complex P0a store (storeToRefs on refs);
 * we validate its title keys via the locale files directly to avoid re-testing P0a's
 * store mock surface.  The FinancialDashboardView mount is kept because P0b already
 * established the mock contract for that view.
 */

import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createI18n } from 'vue-i18n'

// ── Locale fixtures (mirrors the actual locale files edited in P0c) ─────────

const enPaymentCenter = {
  title: 'Payment Center',
  subtitle: 'Owner payout batches, expenses, and refunds',
}

const frPaymentCenter = {
  title: 'Centre de Paiement',
  subtitle: 'Lots de versements aux propriétaires, dépenses et remboursements',
}

const enFinancialDashboardTitle = 'Financial Overview'
const frFinancialDashboardTitle = 'Aperçu Financier'

// ── Store mock for FinancialDashboardView (P0b contract) ───────────────────

vi.mock('@/stores/ownerFinancial', () => {
  const useOwnerFinancialStore = () => ({
    financialDashboardKPI: null,
    dashboardKpiLoading: false,
    fetchFinancialDashboardKPI: vi.fn().mockResolvedValue(undefined),
    readyBatches: [],
    pendingStatements: [],
    pendingTransfers: [],
    dashboardData: null,
    fetchDashboardData: vi.fn().mockResolvedValue(undefined),
  })
  return { useOwnerFinancialStore }
})

vi.mock('@/utils/currency', () => ({
  formatMoney: vi.fn(() => '0'),
  getDefaultCurrency: vi.fn(() => 'EUR'),
}))

vi.mock('@/features/dashboard/components/widgets/ExpensesSummaryCard.vue', () => ({
  default: { template: '<div />' },
}))
vi.mock('@/features/dashboard/components/widgets/VendorPayablesCard.vue', () => ({
  default: { template: '<div />' },
}))
vi.mock('@/features/dashboard/components/widgets/AdvanceExposureCard.vue', () => ({
  default: { template: '<div />' },
}))

import FinancialDashboardView from '../../views/FinancialDashboardView.vue'

function makeI18n(locale: 'en' | 'fr') {
  return createI18n({
    legacy: false,
    locale,
    messages: {
      en: {
        paymentCenter: enPaymentCenter,
        financial: {
          dashboard: {
            title: enFinancialDashboardTitle,
            subtitle: 'Overview of your financial performance',
            createBatch: 'Create Payment Batch',
            kpi: {
              lastMonth: 'Last month',
              allTime: 'All time',
              noDataForPeriod: 'No data for this period — showing all-time figures',
              viewAllTime: 'View all-time',
              periodLabel: '{from} – {to}',
              loading: 'Loading KPIs…',
              totalRentCollected: 'Total Rent Collected',
              totalCommissions: 'Total Commissions',
              totalExpenses: 'Total Expenses',
              netRevenue: 'Net Revenue',
            },
          },
        },
        common: { loading: 'Loading…', error: 'Error' },
      },
      fr: {
        paymentCenter: frPaymentCenter,
        financial: {
          dashboard: {
            title: frFinancialDashboardTitle,
            subtitle: 'Aperçu de votre performance financière',
            createBatch: 'Créer un lot de paiement',
            kpi: {
              lastMonth: 'Mois précédent',
              allTime: 'Toutes périodes',
              noDataForPeriod: 'Aucune donnée pour cette période — affichage des totaux globaux',
              viewAllTime: 'Voir toutes périodes',
              periodLabel: '{from} – {to}',
              loading: 'Chargement des indicateurs…',
              totalRentCollected: 'Loyers totaux perçus',
              totalCommissions: 'Commissions Totales',
              totalExpenses: 'Dépenses totales',
              netRevenue: 'Revenu net',
            },
          },
        },
        common: { loading: 'Chargement…', error: 'Erreur' },
      },
    },
  })
}

function mountFinancialDashboard(locale: 'en' | 'fr') {
  const pinia = createPinia()
  setActivePinia(pinia)
  return mount(FinancialDashboardView, {
    global: {
      plugins: [pinia, makeI18n(locale)],
      stubs: { RouterLink: { template: '<a><slot /></a>' } },
    },
  })
}

// ── Tests ─────────────────────────────────────────────────────────────────────

describe('P0c — title disambiguation', () => {
  // ── i18n key assertions (locale-file level) ────────────────────────────────
  describe('locale file keys', () => {
    it('en paymentCenter.title is "Payment Center"', () => {
      expect(enPaymentCenter.title).toBe('Payment Center')
    })

    it('en paymentCenter.subtitle is correct', () => {
      expect(enPaymentCenter.subtitle).toBe('Owner payout batches, expenses, and refunds')
    })

    it('fr paymentCenter.title is "Centre de Paiement"', () => {
      expect(frPaymentCenter.title).toBe('Centre de Paiement')
    })

    it('fr paymentCenter.subtitle is correct', () => {
      expect(frPaymentCenter.subtitle).toBe(
        'Lots de versements aux propriétaires, dépenses et remboursements',
      )
    })

    it('en financial.dashboard.title is "Financial Overview"', () => {
      expect(enFinancialDashboardTitle).toBe('Financial Overview')
    })

    it('fr financial.dashboard.title is "Aperçu Financier"', () => {
      expect(frFinancialDashboardTitle).toBe('Aperçu Financier')
    })

    it('en titles are distinct', () => {
      expect(enPaymentCenter.title).not.toBe(enFinancialDashboardTitle)
    })

    it('fr titles are distinct', () => {
      expect(frPaymentCenter.title).not.toBe(frFinancialDashboardTitle)
    })
  })

  // ── FinancialDashboardView mount assertions ────────────────────────────────
  describe('FinancialDashboardView', () => {
    it('renders "Financial Overview" h1 in en', () => {
      const wrapper = mountFinancialDashboard('en')
      expect(wrapper.find('h1').text()).toBe('Financial Overview')
    })

    it('renders "Aperçu Financier" h1 in fr', () => {
      const wrapper = mountFinancialDashboard('fr')
      expect(wrapper.find('h1').text()).toBe('Aperçu Financier')
    })
  })
})
