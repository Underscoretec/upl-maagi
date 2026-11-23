import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import BatchPayoutPreview from '../BatchPayoutPreview.vue'
import type { BatchPreviewRow } from '@/types/ownerFinancial'

// Minimal i18n with the required paymentCenter.batch keys
const i18n = createI18n({
  legacy: false,
  locale: 'en',
  messages: {
    en: {
      paymentCenter: {
        batch: {
          previewTitle: 'Batch Preview',
          previewSubtitle: 'Review planned payouts',
          previewConfirm: 'Confirm & run',
          previewCancel: 'Cancel',
          columnOwner: 'Owner',
          columnPeriod: 'Period',
          columnAmount: 'Amount',
          columnStatementPeriod: 'Statement period covered',
        },
      },
      common: { noData: 'No data' },
    },
    fr: {
      paymentCenter: {
        batch: {
          previewTitle: 'Aperçu du lot',
          previewSubtitle: 'Vérifiez les versements prévus',
          previewConfirm: 'Confirmer et lancer',
          previewCancel: 'Annuler',
          columnOwner: 'Propriétaire',
          columnPeriod: 'Période',
          columnAmount: 'Montant',
          columnStatementPeriod: 'Période de relevé couverte',
        },
      },
      common: { noData: 'Aucune donnée' },
    },
  },
})

// Stub formatMoney so tests don't depend on currency util internals
vi.mock('@/utils/currency', () => ({
  formatMoney: vi.fn((m) => `${m.amount} ${m.currency}`),
}))

const sampleRows: BatchPreviewRow[] = [
  {
    owner_id: 'o1',
    owner_name: 'Alice Martin',
    period: '2026-04',
    amount: { amount: 250000, currency: 'XOF' },
    statement_period_covered: '2026-04',
  },
  {
    owner_id: 'o2',
    owner_name: 'Bob Dupont',
    period: '2026-04',
    amount: { amount: 180000, currency: 'XOF' },
    statement_period_covered: '2026-04',
  },
]

function makeWrapper(rows: BatchPreviewRow[] = sampleRows) {
  return mount(BatchPayoutPreview, {
    global: { plugins: [i18n] },
    props: { rows },
  })
}

describe('BatchPayoutPreview', () => {
  it('renders the preview title', () => {
    const wrapper = makeWrapper()
    expect(wrapper.get('[data-testid="preview-title"]').text()).toBe('Batch Preview')
  })

  it('renders a row for each owner', () => {
    const wrapper = makeWrapper()
    const rows = wrapper.findAll('[data-testid="preview-row"]')
    expect(rows).toHaveLength(2)
    expect(rows[0].text()).toContain('Alice Martin')
    expect(rows[1].text()).toContain('Bob Dupont')
  })

  it('renders amount formatted values', () => {
    const wrapper = makeWrapper()
    // formatMoney is mocked to return "amount currency"
    expect(wrapper.text()).toContain('250000 XOF')
    expect(wrapper.text()).toContain('180000 XOF')
  })

  it('emits confirm when the confirm button is clicked', async () => {
    const wrapper = makeWrapper()
    await wrapper.get('[data-testid="preview-confirm-btn"]').trigger('click')
    expect(wrapper.emitted('confirm')).toHaveLength(1)
  })

  it('emits cancel when the cancel button is clicked', async () => {
    const wrapper = makeWrapper()
    await wrapper.get('[data-testid="preview-cancel-btn"]').trigger('click')
    expect(wrapper.emitted('cancel')).toHaveLength(1)
  })

  it('disables the confirm button when rows array is empty', () => {
    const wrapper = makeWrapper([])
    const btn = wrapper.get<HTMLButtonElement>('[data-testid="preview-confirm-btn"]')
    expect(btn.element.disabled).toBe(true)
  })

  it('renders empty state message when rows is empty', () => {
    const wrapper = makeWrapper([])
    expect(wrapper.text()).toContain('No data')
  })

  it('renders the correct column headers', () => {
    const wrapper = makeWrapper()
    const text = wrapper.text()
    expect(text).toContain('Owner')
    expect(text).toContain('Period')
    expect(text).toContain('Amount')
    expect(text).toContain('Statement period covered')
  })

  it('renders in French when locale is fr', async () => {
    const i18nFr = createI18n({
      legacy: false,
      locale: 'fr',
      messages: i18n.global.messages.value,
    })
    const wrapper = mount(BatchPayoutPreview, {
      global: { plugins: [i18nFr] },
      props: { rows: sampleRows },
    })
    expect(wrapper.get('[data-testid="preview-title"]').text()).toBe('Aperçu du lot')
    expect(wrapper.get('[data-testid="preview-confirm-btn"]').text()).toBe('Confirmer et lancer')
  })
})
