import { describe, it, expect, vi, beforeEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import enOwner from '@/locales/enhanced/en/owner.json'
import enPaymentCenter from '@/locales/enhanced/en/paymentCenter.json'
import enDisbursement from '@/locales/enhanced/en/disbursement.json'

const mockList = vi.fn()
vi.mock('@/services/disbursementApi', () => ({ disbursementApi: { list: (...a: unknown[]) => mockList(...a) } }))
const funds = vi.hoisted(() => ({ sheet: vi.fn() }))
vi.mock('@/services/ownerFundsApi', () => ({ ownerFundsApi: funds }))
const plans = vi.hoisted(() => ({ list: vi.fn() }))
vi.mock('@/services/recoveryPlansApi', () => ({ recoveryPlansApi: plans, recoveryPlanErrorCode: () => '' }))
const baseSummary = { ownerName: 'Aya Koné', available: 120000, inProgress: 90000, balance: 210000, deferred: 0, currency: 'XOF' }
vi.mock('@/services/ownerAdvanceApi', () => ({
  ownerAdvanceApi: {
    listForOwner: vi.fn().mockResolvedValue({ items: [
      { status: 'disbursed', outstanding_amount: { amount: 50000, amount_major: 50000, currency: 'XOF' } },
      { status: 'fully_recouped', outstanding_amount: { amount: 0, amount_major: 0, currency: 'XOF' } },
      { status: 'requested', outstanding_amount: { amount: 70000, amount_major: 70000, currency: 'XOF' } },
    ], total: 3 }),
  },
}))

const row = (id: string, over: Record<string, unknown> = {}) => ({
  id, amount: { amount: 140000, currency: 'XOF' }, method: 'mobile_money', status: 'deposited', depositedAt: '2026-12-07T10:00:00Z',
  confirmedAt: null, validatedAt: null, cancelledAt: null, failedAt: null, createdAt: '2026-12-06T10:00:00Z',
  destinationSnapshot: { label: 'Orange Money 07…' }, depositReference: 'MM-0712',
  funding: { source: 'owner_funds', advance: 50000, advanceStatus: 'disbursed', batchId: 'b1', batchReference: 'B20261207-01' }, ...over,
})

async function mountTab() {
  const { default: Tab } = await import('../OwnerDisbursementsTab.vue')
  const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { ...enOwner, owner: (enOwner as Record<string, unknown>).owner ?? enOwner, paymentCenter: enPaymentCenter, disbursement: enDisbursement } } })
  const wrapper = mount(Tab, { props: { ownerId: 'o1' }, global: { plugins: [i18n], stubs: { DisbursementDetailDrawer: { template: '<div data-testid="drawer" :data-id="disbursementId" />', props: ['modelValue', 'disbursementId'] } } } })
  await flushPromises()
  return wrapper
}

describe('OwnerDisbursementsTab', () => {
  beforeEach(() => {
    funds.sheet.mockReset().mockResolvedValue({ summary: baseSummary })
    plans.list.mockReset().mockResolvedValue([])
    mockList.mockReset().mockImplementation(async (f: { statuses?: string[]; pageSize: number }) =>
      f.pageSize === 1
        ? { items: [], total: 4, amountTotal: 1200000, currency: 'XOF' }
        : { items: [row('d1'), row('d2', { funding: null, depositReference: '', status: 'confirmed' })], total: 2 })
  })

  it('shows available, in progress, paid and the advance still to recover', async () => {
    const wrapper = await mountTab()
    expect(wrapper.find('[data-testid="owner-disb-available"]').text()).toMatch(/120.000/)
    expect(wrapper.find('[data-testid="owner-disb-in-progress"]').text()).toMatch(/90.000/)
    expect(wrapper.find('[data-testid="owner-disb-paid"]').text()).toMatch(/1.200.000/)
    expect(wrapper.find('[data-testid="owner-disb-paid"]').text()).toContain('4 disbursements')
    expect(wrapper.find('[data-testid="owner-disb-advance"]').text()).toMatch(/50.000/) // only paid, unrecovered advances
    expect(mockList).toHaveBeenCalledWith(expect.objectContaining({ payeeType: 'owner', payeeId: 'o1', statuses: ['confirmed'], pageSize: 1 }))
  })

  it('offers a recovery plan to an owner who owes, and shows the running plan', async () => {
    let wrapper = await mountTab()
    expect(wrapper.find('[data-testid="owner-recovery"]').exists()).toBe(false) // owes nothing, no plan

    funds.sheet.mockResolvedValue({ summary: { ...baseSummary, available: 0, balance: -300000 } })
    wrapper = await mountTab()
    expect(plans.list).toHaveBeenCalledWith('o1')
    expect(wrapper.find('[data-testid="owner-recovery-create"]').exists()).toBe(true)

    // On a plan that covers what is not yet due: nothing owed now, the plan is shown.
    funds.sheet.mockResolvedValue({ summary: { ...baseSummary, available: 0, balance: -300000, deferred: 300000 } })
    plans.list.mockResolvedValue([
      { id: 'p2', ownerName: 'Aya Koné', currency: 'XOF', total: 300000, debt: 300000, agreementRef: '', notes: '', status: 'approved',
        createdAt: '2026-12-01T00:00:00Z', createdByName: 'Awa', decidedAt: null, decidedByName: '', decisionReason: '', cancelledAt: null,
        dueSoFar: 0, remaining: 300000, instalmentsDue: 0, instalmentsTotal: 1, nextDueOn: '2027-01-01',
        instalments: [{ seq: 1, dueOn: '2027-01-01', amount: 300000, due: false }] },
      { id: 'p1', ownerName: 'Aya Koné', currency: 'XOF', total: 100000, debt: 100000, agreementRef: '', notes: '', status: 'rejected',
        createdAt: '2026-11-01T00:00:00Z', createdByName: 'Awa', decidedAt: null, decidedByName: '', decisionReason: '', cancelledAt: null,
        dueSoFar: 0, remaining: 100000, instalmentsDue: 0, instalmentsTotal: 1, nextDueOn: null, instalments: [] },
    ])
    wrapper = await mountTab()
    expect(wrapper.find('[data-testid="owner-recovery-create"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="owner-recovery"] [data-testid="recovery-plan-p2"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="owner-recovery-history"]').text()).toContain('(1)')
  })

  it('still shows the payments when the plans cannot be read', async () => {
    plans.list.mockRejectedValue(new Error('down'))
    const wrapper = await mountTab()
    expect(wrapper.find('[data-testid="owner-disb-table"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="owner-disb-error"]').exists()).toBe(false)
  })

  it('lists each payment with its advance part, method, proof and batch', async () => {
    const wrapper = await mountTab()
    const first = wrapper.find('[data-testid="owner-disb-row-d1"]').text()
    expect(first).toMatch(/140.000/)
    expect(first).toMatch(/50.000/)
    expect(first).toContain('Orange Money 07…')
    expect(first).toContain('MM-0712')
    expect(first).toContain('Batch B20261207-01')
    await wrapper.find('[data-testid="owner-disb-row-d1"]').trigger('click')
    expect(wrapper.find('[data-testid="drawer"]').attributes('data-id')).toBe('d1')
  })

  it('the In progress card filters to payments not yet confirmed', async () => {
    const wrapper = await mountTab()
    await wrapper.find('[data-testid="owner-disb-in-progress"]').trigger('click')
    await flushPromises()
    expect(mockList).toHaveBeenLastCalledWith(expect.objectContaining({ statuses: ['draft', 'pending_signature', 'deposited'], page: 1 }))
    expect(wrapper.find('[data-testid="owner-disb-available"]').element.tagName).toBe('DIV') // a figure, not a filter
  })
})
