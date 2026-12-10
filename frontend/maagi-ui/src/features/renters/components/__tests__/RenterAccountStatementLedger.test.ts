import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import RenterAccountStatementLedger from '../RenterAccountStatementLedger.vue'
import statementsEn from '@/locales/enhanced/en/statements.json'
import statementsFr from '@/locales/enhanced/fr/statements.json'
import type { RenterAccountStatementView } from '@/types/statements'

function mountLedger(view: RenterAccountStatementView, locale: 'en' | 'fr' = 'en') {
  const i18n = createI18n({
    legacy: false,
    locale,
    messages: { en: { statements: statementsEn }, fr: { statements: statementsFr } },
  })
  return mount(RenterAccountStatementLedger, {
    props: { view },
    global: {
      plugins: [i18n],
      stubs: { InformationCircleIcon: { template: '<span />' } },
    },
  })
}

function makeView(overrides: Partial<RenterAccountStatementView> = {}): RenterAccountStatementView {
  return {
    renter: { name: 'John Renter', code: 'R-001', phone: '0700000000', email: 'john@example.com' },
    lease: {
      property_location: 'Cocody, Abidjan',
      property_type: 'apartment',
      contract_code: 'LSE-2026-001',
      monthly_rent: 150000,
      charges: 10000,
      start_date: '2026-01-01',
    },
    opening_balance: 50000,
    transactions: [
      {
        date: '2026-02-01',
        doc_type: 'notice',
        reference: 'AV-2026-02',
        label: 'Loyer + charges Février 2026',
        debit: 160000,
        credit: 0,
        balance: 210000,
      },
      {
        date: '2026-02-05',
        doc_type: 'receipt',
        reference: 'RCPT-0012',
        label: 'Règlement AV-2026-02',
        debit: 0,
        credit: 160000,
        balance: 50000,
      },
    ],
    total_charged: 160000,
    total_paid: 160000,
    closing_balance: 50000,
    credit_available: 0,
    currency: 'XOF',
    period: 'Janvier 2026 - Octobre 2026',
    statement_date: '2026-10-16',
    period_start_iso: '2026-01-01T00:00:00Z',
    period_end_iso: '2026-10-16T00:00:00Z',
    as_of_iso: '2026-10-16T00:00:00Z',
    ...overrides,
  }
}

describe('RenterAccountStatementLedger', () => {
  it('renders the renter and lease header', () => {
    const wrapper = mountLedger(makeView())
    expect(wrapper.text()).toContain('John Renter')
    expect(wrapper.text()).toContain('R-001')
    expect(wrapper.text()).toContain('0700000000')
    expect(wrapper.text()).toContain('john@example.com')
    expect(wrapper.text()).toContain('Cocody, Abidjan')
    expect(wrapper.text()).toContain('LSE-2026-001')
  })

  it('shows the display name with its salutation when the API supplies one', () => {
    const wrapper = mountLedger(
      makeView({
        renter: {
          name: 'John Renter',
          display_name: 'Mr John Renter',
          salutation: 'mr',
          code: 'R-001',
          phone: '',
          email: '',
        },
      })
    )
    expect(wrapper.text()).toContain('Mr John Renter')
  })

  it('falls back to the plain name without a display name', () => {
    const wrapper = mountLedger(makeView())
    expect(wrapper.text()).toContain('John Renter')
  })

  it('formats money amounts via fromMinorUnits (never raw minor units)', () => {
    const wrapper = mountLedger(makeView())
    // 150000 minor units of a zero-decimal currency (XOF) displays as 150 000, not 150000
    expect(wrapper.text()).toMatch(/150[\s ]000/)
    // Never shows the un-formatted minor-unit value for a multi-digit amount
    expect(wrapper.text()).not.toContain('150000 XOF')
  })

  it('renders the opening balance as "Report à nouveau" / "Balance Brought Forward"', () => {
    const wrapper = mountLedger(makeView())
    expect(wrapper.text()).toContain('Balance Brought Forward')
    expect(wrapper.text()).toMatch(/50[\s ]000/)
  })

  it('renders each transaction row with its doc type, label, debit/credit and running balance', () => {
    const wrapper = mountLedger(makeView())
    const rows = wrapper.findAll('tbody tr')
    // opening row + 2 transaction rows
    expect(rows.length).toBe(3)
    expect(wrapper.text()).toContain('Rent Notice')
    expect(wrapper.text()).toContain('Loyer + charges Février 2026')
    expect(wrapper.text()).toContain('Receipt')
    expect(wrapper.text()).toContain('Règlement AV-2026-02')
  })

  it('shows the empty-transactions message when there are none', () => {
    const wrapper = mountLedger(makeView({ transactions: [] }))
    expect(wrapper.text()).toContain('No transactions for this period')
  })

  it('shows the totals row with total charged/paid/closing balance', () => {
    const wrapper = mountLedger(makeView())
    const footer = wrapper.find('tfoot')
    expect(footer.exists()).toBe(true)
    expect(footer.text()).toContain('Totals')
  })

  it('labels a positive closing balance as "Balance Due"', () => {
    const wrapper = mountLedger(makeView({ closing_balance: 50000 }))
    expect(wrapper.text()).toContain('Balance Due')
  })

  it('labels a negative closing balance as "Credit Balance"', () => {
    const wrapper = mountLedger(makeView({ closing_balance: -20000 }))
    expect(wrapper.text()).toContain('Credit Balance')
  })

  it('labels a zero closing balance as "Settled"', () => {
    const wrapper = mountLedger(makeView({ closing_balance: 0 }))
    expect(wrapper.text()).toContain('Settled')
  })

  it('shows the multi-lease note when present', () => {
    const wrapper = mountLedger(makeView({ multi_lease_note: 'multiple_active_leases' }))
    expect(wrapper.text()).toContain('more than one active lease')
  })

  it('hides the multi-lease note when absent', () => {
    const wrapper = mountLedger(makeView({ multi_lease_note: undefined }))
    expect(wrapper.text()).not.toContain('more than one active lease')
  })

  it('builds the header period range from the ISO fields (EN), never the backend French prose', () => {
    const wrapper = mountLedger(
      makeView({ period_start_iso: '2026-01-01T00:00:00Z', period_end_iso: '2026-10-16T00:00:00Z' })
    )
    expect(wrapper.text()).toContain('Since lease start')
    expect(wrapper.text()).not.toContain('Janvier 2026 - Octobre 2026')
  })

  it('builds the header period range from the ISO fields (FR)', () => {
    const wrapper = mountLedger(
      makeView({ period_start_iso: '2026-01-01T00:00:00Z', period_end_iso: '2026-10-16T00:00:00Z' }),
      'fr'
    )
    expect(wrapper.text()).toContain('Depuis le début du bail')
  })

  it('renders a credit_applied row with a distinct muted badge, not the green receipt style', () => {
    const wrapper = mountLedger(
      makeView({
        transactions: [
          {
            date: '2026-03-05',
            doc_type: 'credit_applied',
            reference: 'ALLOC-0099',
            label: 'Règlement par avoir AV-2026-03',
            debit: 0,
            credit: 160000,
            balance: 0,
          },
        ],
      })
    )
    expect(wrapper.text()).toContain('Credit Settlement')
    expect(wrapper.text()).toContain('Règlement par avoir AV-2026-03')
    const badge = wrapper.findAll('tbody tr')[1].find('span')
    expect(badge.classes()).toContain('bg-slate-100')
    expect(badge.classes()).not.toContain('bg-green-100')
  })

  it('renders localized FR labels', () => {
    const wrapper = mountLedger(makeView(), 'fr')
    expect(wrapper.text()).toContain('Report à nouveau')
    expect(wrapper.text()).toContain("Avis d'échéance")
  })

  it('shows the credit-available row when standing credit is positive', () => {
    const wrapper = mountLedger(makeView({ credit_available: 20000 }))
    const row = wrapper.find('[data-testid="credit-available-row"]')
    expect(row.exists()).toBe(true)
    expect(row.text()).toContain('Credit available')
    expect(row.text()).toMatch(/20[\s ]000/)
  })

  it('hides the credit-available row when there is no standing credit', () => {
    const wrapper = mountLedger(makeView({ credit_available: 0 }))
    expect(wrapper.find('[data-testid="credit-available-row"]').exists()).toBe(false)
  })

  it('renders the credit-available row as informational, separate from the closing balance', () => {
    // A positive credit_available alongside a positive closing_balance
    // (balance due) proves the two are independent — the credit is NOT
    // netted into the balance due.
    const wrapper = mountLedger(makeView({ credit_available: 20000, closing_balance: 50000 }))
    expect(wrapper.text()).toContain('Balance Due')
    expect(wrapper.find('[data-testid="credit-available-row"]').exists()).toBe(true)
  })
})
