/**
 * P1 — Tab naming + subtitles
 *
 * Verifies:
 *  - New tab labels rendered from i18n keys (renterLedgers, ownerTrustLedgers, agencyCashAndPnl)
 *  - Subtitle switches with active tab (data-testid="tab-subtitle")
 *  - Both FR (default) and EN locales produce correct text
 */

import { describe, it, expect, vi, beforeAll } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { createI18n } from 'vue-i18n'

// ---------------------------------------------------------------------------
// Mutable store state — mutated per test
// ---------------------------------------------------------------------------

const storeMock = {
  activeTab: 'renter' as 'renter' | 'owner' | 'agency',
  ownerAccounts: [],
  renterAccounts: [],
  agencyLedgerEntries: [],
  agencyStats: null,
  agencyPeriodSummary: null,
  ownerStats: null,
  renterStats: null,
  isLoading: false,
  isLoadingAgency: false,
  isLoadingAgencyPeriodSummary: false,
  error: null,
  pagination: { page: 1, pageSize: 20, totalItems: 0, totalPages: 1 },
  ledgerPagination: { page: 1, pageSize: 20, totalItems: 0, totalPages: 1 },
  fetchOwnerAccounts: vi.fn().mockResolvedValue(undefined),
  fetchOwnerStats: vi.fn().mockResolvedValue(undefined),
  fetchRenterAccounts: vi.fn().mockResolvedValue(undefined),
  fetchRenterStats: vi.fn().mockResolvedValue(undefined),
  fetchAgencyAccount: vi.fn().mockResolvedValue(undefined),
  fetchAgencyStats: vi.fn().mockResolvedValue(undefined),
  fetchAgencyLedger: vi.fn().mockResolvedValue(undefined),
  fetchAgencyPeriodSummary: vi.fn().mockResolvedValue(undefined),
  setActiveTab: vi.fn(),
  totalRenterOutstanding: { amount: 0, currency: 'XOF' },
  totalOwnerOwed: { amount: 0, currency: 'XOF' },
  clearError: vi.fn(),
  setFilters: vi.fn(),
  setPage: vi.fn(),
  setLedgerPage: vi.fn(),
  // P10
  ledgerFilters: {},
  appliedFilterCount: 0,
  setLedgerFilters: vi.fn(),
  clearLedgerFilters: vi.fn(),
  applyDeepLinkFilters: vi.fn(),
}

vi.mock('@/stores/accountStore', () => ({
  useAccountStore: () => storeMock,
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: vi.fn(), replace: vi.fn() }),
  useRoute: () => ({ query: {} }),
  RouterLink: { template: '<a><slot /></a>', props: ['to'] },
}))

// ---------------------------------------------------------------------------
// i18n messages (both locales, all keys used by the view)
// ---------------------------------------------------------------------------

const status = {
  current: 'Current', in_arrears: 'In Arrears', settling: 'Settling',
  awaiting_payment: 'Awaiting Payment', awaiting_refund: 'Awaiting Refund',
  in_collections: 'In Collections', settled: 'Settled', written_off: 'Written Off',
  active: 'Active', pending_payout: 'Pending Payout', payout_processing: 'Payout Processing',
  overpaid: 'Overpaid', suspended: 'Suspended', closed: 'Closed',
}

const messages = {
  en: {
    accounts: {
      title: 'Account Ledger',
      subtitle: 'Manage renter and owner financial accounts',
      tabs: {
        renter: 'Renter Accounts',
        owner: 'Owner Accounts',
        agency: 'Agency Account',
        renterLedgers: 'Renter Ledgers',
        renterLedgersSubtitle: 'What each renter owes and has paid',
        ownerTrustLedgers: 'Owner Trust Ledgers',
        ownerTrustLedgersSubtitle: "What the agency holds on each owner's behalf",
        agencyCashAndPnl: 'Agency Cash & P&L',
        agencyCashAndPnlSubtitle: 'Commissions earned and operating cash flow',
      },
      stats: { totalRenter: '', inArrears: '', outstanding: '', totalOwner: '', pendingPayout: '', owed: '', netBalance: '', mtdIncome: '', mtdExpenses: '' },
      status,
      empty: { renter: '', renterDescription: '', owner: '', ownerDescription: '', agency: '', agencyDescription: '' },
      search: { renter: '', owner: '' },
      filter: { status: '', all: '' },
      actions: { view: '', backToList: '', dismiss: '', cancel: '' },
      batchLedger: { button: 'Batch Operations' },
      pagination: { showing: 'Showing {from} to {to} of {total}', previous: '', next: '' },
      agency: { readOnlyHint: '' },
      entryType: { credit: 'Credit', debit: 'Debit' },
      movementCategory: {},
      entryMeta: {},
    },
    owner: { badge: { no_managed_properties: '', no_managed_properties_tooltip: '' } },
  },
  fr: {
    accounts: {
      title: 'Grand livre des comptes',
      subtitle: 'Gestion des comptes financiers locataires et propriétaires',
      tabs: {
        renter: 'Comptes locataires',
        owner: 'Comptes propriétaires',
        agency: 'Compte agence',
        renterLedgers: 'Comptes locataires',
        renterLedgersSubtitle: 'Ce que chaque locataire doit et a payé',
        ownerTrustLedgers: 'Comptes propriétaires (fiducie)',
        ownerTrustLedgersSubtitle: "Ce que l'agence détient pour le compte de chaque propriétaire",
        agencyCashAndPnl: 'Trésorerie & résultat agence',
        agencyCashAndPnlSubtitle: 'Commissions perçues et flux opérationnels',
      },
      stats: { totalRenter: '', inArrears: '', outstanding: '', totalOwner: '', pendingPayout: '', owed: '', netBalance: '', mtdIncome: '', mtdExpenses: '' },
      status: {
        current: 'À jour', in_arrears: 'En arriérés', settling: 'En règlement',
        awaiting_payment: 'En attente', awaiting_refund: 'Remboursement', in_collections: 'Recouvrement',
        settled: 'Réglé', written_off: 'Perte', active: 'Actif', pending_payout: 'En attente',
        payout_processing: 'En cours', overpaid: 'Surpayé', suspended: 'Suspendu', closed: 'Fermé',
      },
      empty: { renter: '', renterDescription: '', owner: '', ownerDescription: '', agency: '', agencyDescription: '' },
      search: { renter: '', owner: '' },
      filter: { status: '', all: '' },
      actions: { view: '', backToList: '', dismiss: '', cancel: '' },
      batchLedger: { button: 'Opérations par lot' },
      pagination: { showing: 'Affichage {from} à {to} sur {total}', previous: '', next: '' },
      agency: { readOnlyHint: '' },
      entryType: { credit: 'Crédit', debit: 'Débit' },
      movementCategory: {},
      entryMeta: {},
    },
    owner: { badge: { no_managed_properties: '', no_managed_properties_tooltip: '' } },
  },
} as const

// ---------------------------------------------------------------------------
// Mount helper — single import, mutate storeMock.activeTab before mount
// ---------------------------------------------------------------------------

const RouterLinkStub = { template: '<a><slot /></a>', props: ['to'] }

let AccountsListView: Awaited<ReturnType<typeof import('../AccountsListView.vue')>>['default']

beforeAll(async () => {
  const mod = await import('../AccountsListView.vue')
  AccountsListView = mod.default
})

function mountView(locale: 'en' | 'fr') {
  const i18n = createI18n({ legacy: false, locale, messages })
  return mount(AccountsListView, {
    global: {
      plugins: [createPinia(), i18n],
      stubs: {
        RouterLink: RouterLinkStub,
        EyeIcon: { template: '<span />' },
        DocumentChartBarIcon: { template: '<span />' },
        DocumentTextIcon: { template: '<span />' },
        ArrowsRightLeftIcon: { template: '<span />' },
        UserIcon: { template: '<span />' },
        BuildingOfficeIcon: { template: '<span />' },
        BuildingOffice2Icon: { template: '<span />' },
        BanknotesIcon: { template: '<span />' },
        QueueListIcon: { template: '<span />' },
        MagnifyingGlassIcon: { template: '<span />' },
        BatchLedgerWizard: { template: '<div />' },
        LedgerFilterBar: { template: '<div />', props: ['activeTab', 'modelValue'] },
        AgencyPeriodSummary: { template: '<div />', props: ['summary'] },
      },
    },
  })
}

// ---------------------------------------------------------------------------
// EN: tab labels
// ---------------------------------------------------------------------------

describe('P1 — Tab labels (EN)', () => {
  it('renter tab shows "Renter Ledgers"', async () => {
    storeMock.activeTab = 'renter'
    const w = mountView('en')
    const buttons = w.findAll('button').filter((b) => b.text().includes('Renter Ledgers'))
    expect(buttons.length).toBeGreaterThanOrEqual(1)
    w.unmount()
  })

  it('owner tab shows "Owner Trust Ledgers"', async () => {
    storeMock.activeTab = 'owner'
    const w = mountView('en')
    const buttons = w.findAll('button').filter((b) => b.text().includes('Owner Trust Ledgers'))
    expect(buttons.length).toBeGreaterThanOrEqual(1)
    w.unmount()
  })

  it('agency tab shows "Agency Cash & P&L"', async () => {
    storeMock.activeTab = 'agency'
    const w = mountView('en')
    const buttons = w.findAll('button').filter((b) => b.text().includes('Agency Cash & P&L'))
    expect(buttons.length).toBeGreaterThanOrEqual(1)
    w.unmount()
  })
})

// ---------------------------------------------------------------------------
// EN: subtitles
// ---------------------------------------------------------------------------

describe('P1 — Active-tab subtitle (EN)', () => {
  it('renter tab subtitle', () => {
    storeMock.activeTab = 'renter'
    const w = mountView('en')
    expect(w.find('[data-testid="tab-subtitle"]').text()).toBe('What each renter owes and has paid')
    w.unmount()
  })

  it('owner tab subtitle', () => {
    storeMock.activeTab = 'owner'
    const w = mountView('en')
    expect(w.find('[data-testid="tab-subtitle"]').text()).toBe("What the agency holds on each owner's behalf")
    w.unmount()
  })

  it('agency tab subtitle', () => {
    storeMock.activeTab = 'agency'
    const w = mountView('en')
    expect(w.find('[data-testid="tab-subtitle"]').text()).toBe('Commissions earned and operating cash flow')
    w.unmount()
  })
})

// ---------------------------------------------------------------------------
// FR: tab labels
// ---------------------------------------------------------------------------

describe('P1 — Tab labels (FR)', () => {
  it('renter tab shows "Comptes locataires"', () => {
    storeMock.activeTab = 'renter'
    const w = mountView('fr')
    const buttons = w.findAll('button').filter((b) => b.text().includes('Comptes locataires'))
    expect(buttons.length).toBeGreaterThanOrEqual(1)
    w.unmount()
  })

  it('owner tab shows "Comptes propriétaires (fiducie)"', () => {
    storeMock.activeTab = 'owner'
    const w = mountView('fr')
    const buttons = w.findAll('button').filter((b) => b.text().includes('Comptes propriétaires (fiducie)'))
    expect(buttons.length).toBeGreaterThanOrEqual(1)
    w.unmount()
  })

  it('agency tab shows "Trésorerie & résultat agence"', () => {
    storeMock.activeTab = 'agency'
    const w = mountView('fr')
    const buttons = w.findAll('button').filter((b) => b.text().includes('Trésorerie & résultat agence'))
    expect(buttons.length).toBeGreaterThanOrEqual(1)
    w.unmount()
  })
})

// ---------------------------------------------------------------------------
// FR: subtitles
// ---------------------------------------------------------------------------

describe('P1 — Active-tab subtitle (FR)', () => {
  it('renter tab subtitle', () => {
    storeMock.activeTab = 'renter'
    const w = mountView('fr')
    expect(w.find('[data-testid="tab-subtitle"]').text()).toBe('Ce que chaque locataire doit et a payé')
    w.unmount()
  })

  it('owner tab subtitle', () => {
    storeMock.activeTab = 'owner'
    const w = mountView('fr')
    expect(w.find('[data-testid="tab-subtitle"]').text()).toBe("Ce que l'agence détient pour le compte de chaque propriétaire")
    w.unmount()
  })

  it('agency tab subtitle', () => {
    storeMock.activeTab = 'agency'
    const w = mountView('fr')
    expect(w.find('[data-testid="tab-subtitle"]').text()).toBe('Commissions perçues et flux opérationnels')
    w.unmount()
  })
})
