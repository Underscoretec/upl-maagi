import { describe, it, expect, vi, afterEach } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import enPaymentCenter from '@/locales/enhanced/en/paymentCenter.json'
import type { DisbursementBatch, DisbursementBatchRow } from '@/services/disbursementBatchesApi'
import BatchSendingInstructions from '../BatchSendingInstructions.vue'

const row = (id: string, over: Partial<DisbursementBatchRow>): DisbursementBatchRow => ({
  id, ownerId: id, ownerName: `Owner ${id}`, currency: 'XOF', amount: 0, fromFunds: 100000, advance: 0, method: 'bank_transfer',
  state: 'prepared', errorCode: '', disbursementId: `d-${id}`, disbursementStatus: 'pending_signature', advanceId: null, advanceStatus: '',
  destinationLabel: 'SGBCI ••12', ...over,
})

const batch = (rows: DisbursementBatchRow[]): DisbursementBatch => ({
  id: 'b1', reference: 'B20261207-04', notes: '', createdAt: '', createdByName: '', status: 'ready', hasIssues: false, currency: 'XOF',
  total: 0, fromFundsTotal: 0, advanceTotal: 0, rowsTotal: rows.length, rowsFailed: 0, rowsAwaitingApproval: 0, rowsAdvanceRejected: 0,
  rowsPaid: 0, rowsStopped: 0, rows,
})

function mountIt(b: DisbursementBatch) {
  const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { paymentCenter: enPaymentCenter } } })
  return mount(BatchSendingInstructions, { props: { batch: b }, global: { plugins: [i18n] } })
}

describe('BatchSendingInstructions', () => {
  afterEach(() => vi.restoreAllMocks())

  it('groups the payments still to send by method, with one amount per owner', () => {
    const wrapper = mountIt(batch([
      row('a', { method: 'mobile_money', fromFunds: 90000, advance: 50000, destinationLabel: 'Orange Money ••78', disbursementStatus: 'draft' }),
      row('b', {}),
      row('c', { method: 'check', destinationLabel: '' }),
      row('sent', { disbursementStatus: 'deposited' }),
      row('refused', { state: 'failed' }),
      row('adv', { method: 'cash', disbursementId: null, disbursementStatus: '', fromFunds: 0, advance: 20000, advanceStatus: 'approved', destinationLabel: '' }),
    ]))
    const groups = wrapper.findAll('[data-testid="batch-instructions"] > div > div')
    expect(groups.map(g => g.attributes('data-testid'))).toEqual([
      'batch-instructions-bank_transfer', 'batch-instructions-mobile_money', 'batch-instructions-check', 'batch-instructions-cash',
    ])
    const mobile = wrapper.find('[data-testid="batch-instructions-mobile_money"]').text()
    expect(mobile).toContain('Orange Money ••78')
    expect(mobile).toMatch(/140.000/) // funds and advance together
    expect(wrapper.text()).not.toContain('Owner sent')
    expect(wrapper.text()).not.toContain('Owner refused')
    expect(wrapper.find('[data-testid="batch-instructions-cash"]').text()).toMatch(/20.000/)
    expect(wrapper.find('[data-testid="batch-instructions-noaccount-c"]').exists()).toBe(false) // a cheque needs no account
  })

  it('warns when a transfer has no account to send to', () => {
    const wrapper = mountIt(batch([row('x', { destinationLabel: '' })]))
    expect(wrapper.find('[data-testid="batch-instructions-noaccount-x"]').text()).toContain('No account on file')
  })

  it('downloads each list as a CSV quoting the batch reference', async () => {
    const created: Blob[] = []
    // The test DOM has no object URLs.
    Object.defineProperty(URL, 'createObjectURL', { configurable: true, value: (b: Blob) => { created.push(b); return 'blob:x' } })
    Object.defineProperty(URL, 'revokeObjectURL', { configurable: true, value: () => undefined })
    const click = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => undefined)
    const wrapper = mountIt(batch([row('b', { ownerName: 'SCI "Riviera", Cocody' })]))
    await wrapper.find('[data-testid="batch-instructions-download-bank_transfer"]').trigger('click')
    expect(click).toHaveBeenCalled()
    const text = await new Promise<string>(resolve => {
      const reader = new FileReader()
      reader.onload = () => resolve(String(reader.result))
      reader.readAsText(created[0])
    })
    expect(text).toContain('Owner,Account,Amount,Currency,Reference')
    expect(text).toContain('"SCI ""Riviera"", Cocody",SGBCI ••12,100000,XOF,B20261207-04')
  })

  it('shows nothing once every payment has gone', () => {
    const wrapper = mountIt(batch([row('sent', { disbursementStatus: 'confirmed' })]))
    expect(wrapper.find('[data-testid="batch-instructions"]').exists()).toBe(false)
  })
})
