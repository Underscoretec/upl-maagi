import { describe, it, expect, vi, beforeEach } from 'vitest'
import { flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import enPaymentCenter from '@/locales/enhanced/en/paymentCenter.json'
import enDisbursement from '@/locales/enhanced/en/disbursement.json'
import type { DisbursementBatch } from '@/services/disbursementBatchesApi'

const mockList = vi.fn()
const mockGet = vi.fn()
const mockSign = vi.fn()
const mockSent = vi.fn()
vi.mock('@/services/disbursementBatchesApi', () => ({
  disbursementBatchesApi: {
    list: (...args: unknown[]) => mockList(...args),
    get: (...args: unknown[]) => mockGet(...args),
    requestSignatures: (...args: unknown[]) => mockSign(...args),
    markSent: (...args: unknown[]) => mockSent(...args),
  },
}))

const waiting: DisbursementBatch = {
  id: 'b1', reference: 'B20261207-01', notes: 'December run', createdAt: '2026-12-07T10:00:00Z', createdByName: 'E2E Admin',
  status: 'awaiting_approval', hasIssues: false, currency: 'XOF', total: 904000, fromFundsTotal: 828000, advanceTotal: 76000,
  rowsTotal: 2, rowsFailed: 0, rowsAwaitingApproval: 1, rowsAdvanceRejected: 0, rowsPaid: 0, rowsStopped: 0,
  rows: [
    { id: 'r1', ownerId: 'a', ownerName: 'Aya Koné', currency: 'XOF', amount: 504000, fromFunds: 504000, advance: 0, method: 'bank_transfer', state: 'prepared', errorCode: '', disbursementId: 'd1', disbursementStatus: 'draft', advanceId: null, advanceStatus: '' },
    { id: 'r2', ownerId: 'b', ownerName: 'Jean-Marc Aney', currency: 'XOF', amount: 400000, fromFunds: 324000, advance: 76000, method: 'mobile_money', state: 'prepared', errorCode: '', disbursementId: 'd2', disbursementStatus: 'draft', advanceId: 'a2', advanceStatus: 'requested' },
  ],
}
const done: DisbursementBatch = { ...waiting, id: 'b0', reference: 'B20261201-01', status: 'completed', hasIssues: true, advanceTotal: 0, rows: [] }

async function mountTab() {
  const { default: Tab } = await import('../PaymentCenterBatchesTab.vue')
  const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { paymentCenter: enPaymentCenter, disbursement: enDisbursement } } })
  const wrapper = mount(Tab, { global: { plugins: [i18n], stubs: { Teleport: true, RouterLink: RouterLinkStub } } })
  await flushPromises()
  return wrapper
}

describe('PaymentCenterBatchesTab', () => {
  beforeEach(() => {
    mockList.mockReset().mockResolvedValue([waiting, done])
    mockGet.mockReset().mockResolvedValue(waiting)
  })

  it('lists batches with their funding and status', async () => {
    const wrapper = await mountTab()
    expect(wrapper.findAll('[data-testid^="batch-row-"]')).toHaveLength(2)
    expect(wrapper.find('[data-testid="batch-status-b1"]').text()).toBe('Waiting for approval')
    expect(wrapper.find('[data-testid="batch-status-b0"]').text()).toBe('Completed')
    expect(wrapper.find('[data-testid="batch-issues-b0"]').exists()).toBe(true)
    expect(wrapper.emitted('loaded')?.[0]).toEqual([2])
  })

  it('opens a batch with each owner’s funding and where it stands', async () => {
    const wrapper = await mountTab()
    await wrapper.find('[data-testid="batch-row-b1"]').trigger('click')
    await flushPromises()

    expect(mockGet).toHaveBeenCalledWith('b1')
    expect(wrapper.find('[data-testid="batch-detail-approval"]').text()).toContain('1 advance waits for the agency owner')
    const aney = wrapper.find('[data-testid="batch-detail-row-b"]')
    expect(aney.text()).toContain('Advance waiting for approval')
    expect(aney.text()).toContain('Mobile money')
  })

  it('sends drafts for signature and shows rows that could not go', async () => {
    mockSign.mockResolvedValue({ batch: waiting, done: 1, notDone: [{ rowId: 'r2', ownerName: 'Jean-Marc Aney', code: 'advance_awaiting_approval' }] })
    const wrapper = await mountTab()
    await wrapper.find('[data-testid="batch-row-b1"]').trigger('click')
    await flushPromises()

    expect(wrapper.find('[data-testid="batch-mark-sent"]').exists()).toBe(false)
    await wrapper.find('[data-testid="batch-request-signature"]').trigger('click')
    await flushPromises()
    expect(mockSign).toHaveBeenCalledWith('b1')
    expect(wrapper.find('[data-testid="batch-action-message"]').text()).toContain('1 disbursement sent for signature.')
    expect(wrapper.find('[data-testid="batch-action-not-done"]').text()).toContain('Jean-Marc Aney: The advance is waiting for approval.')
  })

  it('records signed payments as sent, one payment per owner with the advance', async () => {
    const ready: DisbursementBatch = {
      ...waiting, status: 'ready', rowsAwaitingApproval: 0,
      rows: [{ ...waiting.rows[1], disbursementStatus: 'pending_signature', advanceStatus: 'approved' }],
    }
    mockGet.mockResolvedValue(ready)
    mockSent.mockResolvedValue({ batch: { ...ready, status: 'sending' }, done: 1, notDone: [] })
    const wrapper = await mountTab()
    await wrapper.find('[data-testid="batch-row-b1"]').trigger('click')
    await flushPromises()

    expect(wrapper.find('[data-testid="batch-detail-row-b"]').text()).toMatch(/400.000.F.CFA/)
    const send = wrapper.find('[data-testid="batch-mark-sent"]')
    expect(send.text()).toBe('Record as sent (1)')
    expect(send.attributes('disabled')).toBeDefined()
    await wrapper.find('[data-testid="batch-send-reference"]').setValue(' VIR-0712 ')
    await wrapper.find('[data-testid="batch-mark-sent"]').trigger('click')
    await flushPromises()
    expect(mockSent).toHaveBeenCalledWith('b1', 'VIR-0712')
    expect(wrapper.find('[data-testid="batch-action-message"]').text()).toContain('1 payment recorded as sent.')
  })

  it('explains a refused action', async () => {
    const ready: DisbursementBatch = { ...waiting, rows: [{ ...waiting.rows[0], disbursementStatus: 'pending_signature' }] }
    mockGet.mockResolvedValue(ready)
    mockSent.mockRejectedValue(Object.assign(new Error('Bad Request'), { code: 'batch_reference_required' }))
    const wrapper = await mountTab()
    await wrapper.find('[data-testid="batch-row-b1"]').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="batch-send-reference"]').setValue('x')
    await wrapper.find('[data-testid="batch-mark-sent"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="batch-action-message"]').text()).toBe('Enter the payment reference.')
  })

  it('explains an empty list', async () => {
    mockList.mockResolvedValueOnce([])
    const wrapper = await mountTab()
    expect(wrapper.find('[data-testid="batches-empty"]').exists()).toBe(true)
  })
})
