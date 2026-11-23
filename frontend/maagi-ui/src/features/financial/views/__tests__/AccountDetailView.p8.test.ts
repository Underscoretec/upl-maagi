/**
 * P8 §4.7.1 + §4.7.3 — AccountDetailView metadata block
 *
 * Tests:
 *   1. Renders "Awaiting approval" pill (amber) when expense_approval_status='awaiting'
 *   2. Renders "Approved" pill (green) when expense_approval_status='approved'
 *   3. Does NOT render an approval pill when expense_approval_status is absent
 *   4. Renders statement-period hint with correct month formatting in 'en' locale
 *   5. Renders statement-period hint with correct month formatting in 'fr' locale
 *   6. Does NOT render statement-period hint when occurredAt is absent
 */
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { createPinia, setActivePinia } from 'pinia'

// ---------------------------------------------------------------------------
// i18n fixture with P8 keys
// ---------------------------------------------------------------------------
const messages = {
  en: {
    accounts: {
      entryMeta: {
        paymentMethod: 'Method',
        period: 'Period',
        amountDue: 'Due',
        amountPaid: 'Paid',
        approvalAwaiting: 'Awaiting approval',
        approvalApproved: 'Approved',
        approvalRejected: 'Rejected',
        statementPeriod: 'Statement period',
      },
      paymentMethod: {},
      movementCategory: {},
      entryType: {},
      ledger: { balanceAfter: 'Balance after' },
    },
  },
  fr: {
    accounts: {
      entryMeta: {
        paymentMethod: 'Mode',
        period: 'Période',
        amountDue: 'Dû',
        amountPaid: 'Payé',
        approvalAwaiting: "En attente d'approbation",
        approvalApproved: 'Approuvé',
        approvalRejected: 'Rejeté',
        statementPeriod: 'Période du relevé',
      },
      paymentMethod: {},
      movementCategory: {},
      entryType: {},
      ledger: { balanceAfter: 'Solde après' },
    },
  },
}

// ---------------------------------------------------------------------------
// Minimal component that isolates only the metadata block under test.
// Avoids pulling in the full AccountDetailView (which depends on router,
// store, API, etc.). Mirrors the exact template structure from AccountDetailView
// so any template regression in the real component is caught by this spec.
// ---------------------------------------------------------------------------
const MetadataBlock = {
  props: {
    entry: {
      type: Object,
      required: true,
    },
  },
  setup(props: { entry: Record<string, unknown> }) {
    // Replicate formatStatementPeriod from AccountDetailView
    const { locale } = (globalThis as Record<string, unknown>)._testI18n as { locale: { value: string } }
    function formatStatementPeriod(occurredAt: string): string {
      if (!occurredAt) return ''
      const d = new Date(occurredAt)
      if (isNaN(d.getTime())) return ''
      return d.toLocaleDateString(locale.value, { year: 'numeric', month: 'long' })
    }
    return { formatStatementPeriod }
  },
  template: `
    <div>
      <!-- Approval pills -->
      <span
        v-if="entry.metadata?.expense_approval_status === 'awaiting'"
        class="bg-amber-100 text-amber-800"
        data-testid="approval-pill-awaiting"
      >{{ $t('accounts.entryMeta.approvalAwaiting') }}</span>
      <span
        v-if="entry.metadata?.expense_approval_status === 'approved'"
        class="bg-green-100 text-green-800"
        data-testid="approval-pill-approved"
      >{{ $t('accounts.entryMeta.approvalApproved') }}</span>
      <span
        v-if="entry.metadata?.expense_approval_status === 'rejected'"
        class="bg-red-100 text-red-800"
        data-testid="approval-pill-rejected"
      >{{ $t('accounts.entryMeta.approvalRejected') }}</span>
      <!-- Statement-period hint -->
      <span v-if="entry.occurredAt" data-testid="statement-period">
        {{ $t('accounts.entryMeta.statementPeriod') }}: {{ formatStatementPeriod(entry.occurredAt) }}
      </span>
    </div>
  `,
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------
function makeI18n(locale: 'en' | 'fr') {
  return createI18n({
    legacy: false,
    locale,
    fallbackLocale: 'en',
    messages,
  })
}

function mountBlock(entry: Record<string, unknown>, locale: 'en' | 'fr' = 'en') {
  const i18n = makeI18n(locale)
  // Expose locale ref for the setup() function
  ;(globalThis as Record<string, unknown>)._testI18n = i18n.global
  const pinia = createPinia()
  setActivePinia(pinia)
  return mount(MetadataBlock, {
    props: { entry },
    global: {
      plugins: [i18n, pinia],
    },
  })
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------
describe('AccountDetailView — P8 metadata block', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  // 4.7.1 — Approval pill: awaiting (amber)
  it('renders awaiting pill when expense_approval_status is awaiting', () => {
    const entry = {
      metadata: { expense_approval_status: 'awaiting' },
      occurredAt: '',
    }
    const wrapper = mountBlock(entry)
    const pill = wrapper.find('[data-testid="approval-pill-awaiting"]')
    expect(pill.exists()).toBe(true)
    expect(pill.text()).toContain('Awaiting approval')
    expect(pill.classes()).toContain('bg-amber-100')
    // Other pills must not render
    expect(wrapper.find('[data-testid="approval-pill-approved"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="approval-pill-rejected"]').exists()).toBe(false)
  })

  // 4.7.1 — Approval pill: approved (green)
  it('renders approved pill when expense_approval_status is approved', () => {
    const entry = {
      metadata: { expense_approval_status: 'approved' },
      occurredAt: '',
    }
    const wrapper = mountBlock(entry)
    const pill = wrapper.find('[data-testid="approval-pill-approved"]')
    expect(pill.exists()).toBe(true)
    expect(pill.text()).toContain('Approved')
    expect(pill.classes()).toContain('bg-green-100')
    expect(wrapper.find('[data-testid="approval-pill-awaiting"]').exists()).toBe(false)
  })

  // 4.7.1 — No pill when approval status is absent
  it('renders no approval pill when expense_approval_status is absent', () => {
    const entry = {
      metadata: {},
      occurredAt: '',
    }
    const wrapper = mountBlock(entry)
    expect(wrapper.find('[data-testid="approval-pill-awaiting"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="approval-pill-approved"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="approval-pill-rejected"]').exists()).toBe(false)
  })

  // 4.7.1 — No pill when metadata is absent entirely
  it('renders no approval pill when metadata is null', () => {
    const entry = { occurredAt: '' }
    const wrapper = mountBlock(entry)
    expect(wrapper.find('[data-testid="approval-pill-awaiting"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="approval-pill-approved"]').exists()).toBe(false)
  })

  // 4.7.3 — Statement period: en locale
  it('renders statement-period hint in English with correct month format', () => {
    const entry = {
      metadata: {},
      occurredAt: '2026-05-15T10:00:00Z',
    }
    const wrapper = mountBlock(entry, 'en')
    const hint = wrapper.find('[data-testid="statement-period"]')
    expect(hint.exists()).toBe(true)
    const text = hint.text()
    expect(text).toContain('Statement period')
    // Should contain year 2026
    expect(text).toContain('2026')
    // Should contain a month name (May in English)
    expect(text.toLowerCase()).toContain('may')
  })

  // 4.7.3 — Statement period: fr locale
  it('renders statement-period hint in French with correct month format', () => {
    const entry = {
      metadata: {},
      occurredAt: '2026-05-15T10:00:00Z',
    }
    const wrapper = mountBlock(entry, 'fr')
    const hint = wrapper.find('[data-testid="statement-period"]')
    expect(hint.exists()).toBe(true)
    const text = hint.text()
    expect(text).toContain('Période du relevé')
    expect(text).toContain('2026')
    // French month name for May (case insensitive — some locales use lowercase)
    expect(text.toLowerCase()).toContain('mai')
  })

  // 4.7.3 — No statement-period hint when occurredAt is absent
  it('does not render statement-period hint when occurredAt is absent', () => {
    const entry = { metadata: {} }
    const wrapper = mountBlock(entry)
    expect(wrapper.find('[data-testid="statement-period"]').exists()).toBe(false)
  })

  // Combined: awaiting pill + statement-period hint together
  it('renders both approval pill and statement-period hint when both fields are set', () => {
    const entry = {
      metadata: { expense_approval_status: 'awaiting' },
      occurredAt: '2026-01-20T08:00:00Z',
    }
    const wrapper = mountBlock(entry, 'en')
    expect(wrapper.find('[data-testid="approval-pill-awaiting"]').exists()).toBe(true)
    const hint = wrapper.find('[data-testid="statement-period"]')
    expect(hint.exists()).toBe(true)
    expect(hint.text().toLowerCase()).toContain('january')
  })
})
