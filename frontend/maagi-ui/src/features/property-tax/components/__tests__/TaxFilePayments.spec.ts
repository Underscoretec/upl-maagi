import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import enTax from '@/locales/enhanced/en/tax.json'
import TaxFilePayments from '../TaxFilePayments.vue'
import type { TaxPaymentAllocation } from '@/services/taxPaymentApi'
import type { TaxFileDetail } from '../../utils/taxFiles'
import type { OutsidePayment } from '../../utils/taxOutsidePayments'

function alloc(id: string, status: TaxPaymentAllocation['status'], receipt: TaxPaymentAllocation['receipt_status']): TaxPaymentAllocation {
  return {
    id, disbursement_id: 'd1', dossier_id: 'f1', installment_id: 'i1', owner_id: 'o1', owner_name: 'Adjo', owner_salutation: '',
    asset_label: 'Villa A', fiscal_year: 2026, instalment_number: 2, due_date: '2026-12-31T00:00:00Z', accounting_post: '',
    amount: 100000, from_reserve: 100000, advance: 0, currency: 'XOF', status, receipt_status: receipt,
    sent_at: status === 'sent' ? '2026-12-10T10:00:00Z' : undefined, created_at: '2026-12-01T10:00:00Z',
  }
}
function outside(id: string, over: Partial<OutsidePayment>): OutsidePayment {
  return {
    id, payment_id: id, source: 'owner_direct', status: 'completed', instalment_id: 'i1', instalment_number: 3, fiscal_year: 2026, amount: 8000, currency: 'XOF',
    payment_date: '2026-12-15T00:00:00Z', receipt_status: 'missing', counts_as_paid: true, cancellable: true, replaced_amount: 0, created_at: '2026-12-15T00:00:00Z', ...over,
  }
}
function file(payments: TaxPaymentAllocation[], outsidePayments: OutsidePayment[]): TaxFileDetail {
  return { id: 'f1', status: 'open', currency: 'XOF', obligations: [], payments, outside_payments: outsidePayments } as unknown as TaxFileDetail
}
const push = vi.fn()
vi.mock('vue-router', () => ({ useRouter: () => ({ push }) }))

const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { tax: enTax, common: { cancel: 'Cancel', close: 'Close' } } } })
const stubs = { RecordOwnerPaymentDialog: true, PaidToDateDialog: true, 'router-link': true }

describe('TaxFilePayments', () => {
  it('lists payments with their status and a missing receipt for sent ones only', () => {
    const w = mount(TaxFilePayments, {
      props: { file: file([alloc('a', 'sent', 'missing'), alloc('b', 'planned', 'missing'), alloc('c', 'released', 'missing')], []) },
      global: { plugins: [i18n], stubs },
    })
    const rows = w.findAll('[data-testid="tax-file-payment"]')
    expect(rows).toHaveLength(3)
    expect(rows[0].text()).toContain('Paid')
    expect(rows[0].text()).toContain('Receipt missing')
    expect(rows[0].text()).toContain('Payment Center')
    expect(rows[1].text()).toContain('Planned')
    expect(rows[1].text()).not.toContain('Receipt')
    expect(rows[2].text()).toContain('Released')
  })

  it('shows outside payments with their source, a payment in progress apart, and cancel where allowed', () => {
    const w = mount(TaxFilePayments, {
      props: {
        canManage: true,
        file: file([alloc('a', 'sent', 'verified')], [
          outside('o1', {}),
          outside('o2', { source: 'migration', receipt_status: '', cancellable: false, payment_id: 'o2' }),
          outside('o3', { source: 'dgi_statement', status: 'in_progress', counts_as_paid: false, cancellable: false, instalment_number: 0, receipt_status: 'statement' }),
        ]),
      },
      global: { plugins: [i18n], stubs },
    })
    const rows = w.findAll('[data-testid="tax-file-payment"]')
    expect(rows).toHaveLength(4)
    const text = w.text()
    expect(text).toContain('Paid by the owner')
    expect(text).toContain('Paid to date')
    expect(text).toContain('To confirm with a statement')
    expect(text).toContain('DGI statement')
    expect(w.find('[data-status="in_progress"]').text()).toContain('In progress')
    expect(w.find('[data-testid="tax-file-in-progress-total"]').exists()).toBe(true)
    expect(w.findAll('[data-testid="tax-file-payment-cancel"]')).toHaveLength(1)
    expect(w.find('[data-testid="tax-file-record-owner-payment"]').exists()).toBe(true)
  })

  it('offers no action to a user who cannot manage tax', () => {
    const w = mount(TaxFilePayments, { props: { file: file([], [outside('o1', {})]) }, global: { plugins: [i18n], stubs } })
    expect(w.find('[data-testid="tax-file-record-owner-payment"]').exists()).toBe(false)
    expect(w.find('[data-testid="tax-file-payment-cancel"]').exists()).toBe(false)
  })

  it('links a payment to its receipt and offers to verify a received one', () => {
    const a = { ...alloc('a', 'sent', 'received'), receipt_id: 'r1', receipt_number: 'Q-77' }
    const w = mount(TaxFilePayments, {
      props: { canManage: true, file: file([a], []) },
      global: { plugins: [i18n], stubs: { ...stubs, 'router-link': { template: '<a><slot /></a>' } } },
    })
    expect(w.find('[data-testid="tax-file-payment-receipt-link"]').exists()).toBe(true)
    expect(w.find('[data-testid="tax-file-payment-receipt-link"]').text()).toContain('Q-77')
    expect(w.find('[data-testid="tax-file-payment-receipt-verify"]').exists()).toBe(true)
    expect(w.find('[data-testid="tax-file-payment-record-receipt"]').exists()).toBe(false)
  })

  it('opens the receipt page for a paid payment without a receipt, with the payment and its post', async () => {
    const a = { ...alloc('a1', 'sent', 'missing'), accounting_post: '908' }
    const w = mount(TaxFilePayments, { props: { canManage: true, file: file([a], [outside('o1', { id: 'row1' })]) }, global: { plugins: [i18n], stubs } })
    const buttons = w.findAll('[data-testid="tax-file-payment-record-receipt"]')
    expect(buttons).toHaveLength(2)
    await buttons[0].trigger('click')
    expect(push).toHaveBeenCalled()
    const arg = push.mock.calls[0][0]
    expect(arg.name).toBe('property-tax-receipt-new')
    expect(arg.query.dossier).toBe('f1')
    expect(Object.values(arg.query).join(' ')).toMatch(/row1|a1/)
  })

  it('offers no receipt action to a user who cannot manage tax', () => {
    const w = mount(TaxFilePayments, { props: { file: file([alloc('a', 'sent', 'missing')], []) }, global: { plugins: [i18n], stubs } })
    expect(w.find('[data-testid="tax-file-payment-record-receipt"]').exists()).toBe(false)
  })
})
