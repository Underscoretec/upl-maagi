/**
 * Sort out a statement line: the owner and what the line was. Each outcome sends only what it needs;
 * lines that record nothing need no owner.
 */
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import enPaymentCenter from '@/locales/enhanced/en/paymentCenter.json'
import type { PaymentException } from '@/services/paymentExceptionsApi'

const patch = vi.hoisted(() => vi.fn())
vi.mock('@/services/reviewItemApi', () => ({
  reviewItemApi: { patch },
  reviewErrorCode: (err: unknown) => (err as { code?: string })?.code,
}))

const line: PaymentException = {
  key: 'statement_line:r1', kind: 'statement_line', group: 'exception', entityId: 'r1', payeeType: 'owner', payeeId: 'o1',
  payeeName: 'Christelle Flora Adjo', amount: 2200000, currency: 'XOF', since: '2026-01-07T00:00:00Z', reference: 'legacy:18196',
  batchId: null, detail: 'outside_period', description: 'Le montant a été encaissé par le propriétaire le 01 novembre 2025.',
  category: 'repair', assigneeId: null, assigneeName: '', note: '', noteBy: '', noteAt: null, resolution: '', resolvedBy: '', resolvedAt: null,
}

async function mountDialog(over: Partial<PaymentException> = {}) {
  const { default: Dialog } = await import('../SortOutLineDialog.vue')
  const i18n = createI18n({
    legacy: false, locale: 'en',
    messages: { en: { paymentCenter: enPaymentCenter, common: { cancel: 'Cancel' }, expenses: { category: { repair: 'Repair', other: 'Other' } } } },
  })
  return mount(Dialog, { props: { item: { ...line, ...over } }, global: { plugins: [i18n] } })
}

describe('SortOutLineDialog', () => {
  beforeEach(() => patch.mockReset().mockResolvedValue({}))

  it('shows the line and why it needs sorting out', async () => {
    const w = await mountDialog()
    expect(w.find('[data-testid="sort-out-line"]').text()).toContain('encaissé par le propriétaire')
    expect(w.find('[data-testid="sort-out-reason"]').text()).toBe('The line names a date before the import period.')
    expect(w.find('[data-testid="owner-picked"]').text()).toContain('Christelle Flora Adjo')
  })

  it('records an owner expense with the suggested category', async () => {
    const w = await mountDialog()
    await w.find('form').trigger('submit')
    await flushPromises()
    expect(patch).toHaveBeenCalledWith('r1', { action: 'decide', outcome: 'owner_cost', owner_id: 'o1', category: 'repair', note: undefined })
    expect(w.emitted('done')).toBeTruthy()
  })

  it('records a payment to the owner with how it was paid', async () => {
    const w = await mountDialog()
    await w.find('[data-testid="sort-out-outcome-owner_payout"]').setValue(true)
    expect(w.find('[data-testid="sort-out-category"]').exists()).toBe(false)
    await w.find('[data-testid="sort-out-method"]').setValue('bank_transfer')
    await w.find('form').trigger('submit')
    await flushPromises()
    expect(patch).toHaveBeenCalledWith('r1', { action: 'decide', outcome: 'owner_payout', owner_id: 'o1', method: 'bank_transfer', note: undefined })
  })

  it('a duplicate needs no owner and records nothing', async () => {
    const w = await mountDialog({ payeeId: '', payeeName: '' })
    await w.find('[data-testid="sort-out-outcome-duplicate"]').setValue(true)
    expect(w.find('[data-testid="owner-search"]').exists()).toBe(false)
    await w.find('form').trigger('submit')
    await flushPromises()
    expect(patch).toHaveBeenCalledWith('r1', { action: 'decide', outcome: 'duplicate', note: undefined })
  })

  it('asks for an owner when the outcome needs one, and explains refusals', async () => {
    const w = await mountDialog({ payeeId: '', payeeName: '' })
    await w.find('form').trigger('submit')
    expect(patch).not.toHaveBeenCalled()
    expect(w.find('[data-testid="sort-out-error"]').text()).toBe('Choose the owner this line belongs to.')

    patch.mockRejectedValueOnce(Object.assign(new Error('Conflict'), { code: 'review_item_decided' }))
    await w.find('[data-testid="sort-out-outcome-agency_cost"]').setValue(true)
    await w.find('form').trigger('submit')
    await flushPromises()
    expect(w.find('[data-testid="sort-out-error"]').text()).toBe('This line has already been sorted out.')
  })
})
