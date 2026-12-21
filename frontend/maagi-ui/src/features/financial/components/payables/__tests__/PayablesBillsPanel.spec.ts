import { describe, it, expect, vi, beforeEach } from 'vitest'
import { flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import enPaymentCenter from '@/locales/enhanced/en/paymentCenter.json'
import enExpenses from '@/locales/enhanced/en/expenses.json'
import enCommon from '@/locales/enhanced/en/common.json'

const mockList = vi.fn()
const mockPaid = vi.fn()
vi.mock('@/features/expenses/services/expenseApi', () => ({
  expensesApiClient: {
    listExpenses: (...args: unknown[]) => mockList(...args),
    markExpensePaid: (...args: unknown[]) => mockPaid(...args),
  },
}))
vi.mock('@/stores/paymentMethods', () => ({
  usePaymentMethodsStore: () => ({ load: vi.fn().mockResolvedValue(undefined), options: () => [{ value: 'orange_money', label: 'Orange Money' }] }),
}))
const mockToastSuccess = vi.fn()
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ success: mockToastSuccess, error: vi.fn() }) }))

const money = (n: number) => ({ amount: n, amount_major: n, currency: 'XOF' })
const bill = (id: string, over: Record<string, unknown>) => ({
  id, description: 'Réparation plomberie', vendor_name: 'Plomberie Konan', total_amount: money(85000),
  bearer_type: 'owner', funded_by: 'owner_funds', status: 'approved', ...over,
})

async function mountPanel(props: Record<string, unknown> = {}) {
  const { default: Panel } = await import('../PayablesBillsPanel.vue')
  const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { paymentCenter: enPaymentCenter, expenses: enExpenses, common: enCommon } } })
  const wrapper = mount(Panel, { props, global: { plugins: [i18n], stubs: { RouterLink: RouterLinkStub, Teleport: true } } })
  await flushPromises()
  return wrapper
}

describe('PayablesBillsPanel', () => {
  beforeEach(() => {
    mockList.mockReset().mockResolvedValue({
      expenses: [
        bill('later', { due_date: '2026-12-20' }),
        bill('advance', { due_date: '2026-12-10', funded_by: 'agency_advance' }),
        bill('agency', { bearer_type: 'agency', vendor_name: '', recipient_name: 'CIE' }),
      ],
      total: 3,
    })
  })

  it('lists approved bills soonest due first, with who pays them', async () => {
    const wrapper = await mountPanel()
    expect(mockList).toHaveBeenCalledWith({ status: 'approved' }, 1, 50)
    expect(wrapper.emitted('loaded')?.[0]).toEqual([3])
    const ids = wrapper.findAll('tr[data-testid^="payables-bill-"]').map(r => r.attributes('data-testid'))
    expect(ids).toEqual(['payables-bill-advance', 'payables-bill-later', 'payables-bill-agency'])
    expect(wrapper.find('[data-testid="payables-bill-funding-advance"]').text()).toBe('Agency advance')
    expect(wrapper.find('[data-testid="payables-bill-funding-later"]').text()).toBe("Owner's funds")
    expect(wrapper.find('[data-testid="payables-bill-funding-agency"]').text()).toBe('Agency funds')
    expect(wrapper.find('[data-testid="payables-bill-agency"]').text()).toContain('CIE')
    expect(wrapper.find('[data-testid="payables-bills-total"]').text()).toMatch(/3 bills · 255.000/)
    expect(wrapper.find('[data-testid="payables-bill-open-advance"]').text()).toBe('View')
  })

  it('pays a bill from the Payment Center, with the day, method and reference', async () => {
    mockPaid.mockResolvedValue({})
    const wrapper = await mountPanel()
    await wrapper.find('[data-testid="payables-bill-pay-later"]').trigger('click')
    const dialog = wrapper.find('[data-testid="expense-pay-dialog"]')
    expect(dialog.text()).toMatch(/Plomberie Konan · 85.000/)
    await wrapper.find('[data-testid="paid-at"]').setValue('2026-12-07')
    await wrapper.find('[data-testid="paid-channel"]').setValue('orange_money')
    await wrapper.find('[data-testid="paid-reference"]').setValue(' OM-7781 ')
    mockList.mockClear()
    await wrapper.find('[data-testid="expense-pay-dialog"] form').trigger('submit')
    await flushPromises()

    expect(mockPaid).toHaveBeenCalledWith('later', '2026-12-07T00:00:00Z', { channel: 'orange_money', payment_reference: 'OM-7781' })
    expect(wrapper.emitted('paid')).toHaveLength(1)
    expect(mockToastSuccess).toHaveBeenCalledWith('Bill recorded as paid.')
    expect(mockList).toHaveBeenCalled() // reloaded: the paid bill leaves Payables
    expect(wrapper.find('[data-testid="expense-pay-dialog"]').exists()).toBe(false)
  })

  it('keeps the dialog open with a sentence when the payment is refused', async () => {
    mockPaid.mockRejectedValue(Object.assign(new Error('Bad Request'), { code: 'something_technical' }))
    const wrapper = await mountPanel()
    await wrapper.find('[data-testid="payables-bill-pay-later"]').trigger('click')
    await wrapper.find('[data-testid="expense-pay-dialog"] form').trigger('submit')
    await flushPromises()
    const error = wrapper.find('[data-testid="expense-pay-error"]').text()
    expect(error).not.toContain('something_technical')
    expect(error.length).toBeGreaterThan(5)
    expect(wrapper.emitted('paid')).toBeUndefined()
  })

  it("offers a vendor's bill a vendor payment or a record of payment, and shows one under way", async () => {
    mockList.mockReset().mockResolvedValue({
      expenses: [
        bill('vendor', { vendor_id: 'v1' }),
        bill('paying', { vendor_id: 'v1', payment_in_progress: { disbursement_id: 'd1', disbursement_status: 'pending_signature' } }),
      ],
      total: 2,
    })
    const wrapper = await mountPanel()
    expect(wrapper.find('[data-testid="payables-bill-in-progress-paying"]').text()).toContain('Payment in progress')
    expect(wrapper.find('[data-testid="payables-bill-pay-paying"]').exists()).toBe(false)

    await wrapper.find('[data-testid="payables-bill-pay-vendor"]').trigger('click')
    expect(wrapper.find('[data-testid="payables-bill-pay-menu-vendor"]').exists()).toBe(true)
    await wrapper.find('[data-testid="payables-bill-prepare-vendor"]').trigger('click')
    expect(wrapper.emitted('prepare')?.[0]?.[0]).toMatchObject({ id: 'vendor', vendor_id: 'v1' })
    expect(wrapper.find('[data-testid="payables-bill-pay-menu-vendor"]').exists()).toBe(false)

    await wrapper.find('[data-testid="payables-bill-pay-vendor"]').trigger('click')
    await wrapper.find('[data-testid="payables-bill-already-paid-vendor"]').trigger('click')
    expect(wrapper.find('[data-testid="expense-pay-dialog"]').exists()).toBe(true)
  })

  it('in History, lists bills paid in the period with the server total and more pages', async () => {
    mockList.mockReset()
      .mockResolvedValueOnce({ expenses: [bill('p1', { status: 'paid', paid_date: '2026-09-10' })], total: 2, amount_total: 170000, currency: 'XOF' })
      .mockResolvedValueOnce({ expenses: [bill('p2', { status: 'paid', paid_date: '2026-09-20' })], total: 2 })
    const wrapper = await mountPanel({ mode: 'paid', paidFrom: '2026-09-01', paidTo: '2026-09-30' })

    expect(mockList).toHaveBeenCalledWith({ status: 'paid', paid_from: '2026-09-01', paid_to: '2026-09-30' }, 1, 50)
    expect(wrapper.find('[data-testid="payables-bills"]').text()).toContain('Supplier bills paid')
    expect(wrapper.find('[data-testid="payables-bills-total"]').text()).toMatch(/2 bills · 170.000/)
    expect(wrapper.find('[data-testid="payables-bill-pay-p1"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="payables-bill-p1"]').text()).toContain('Sep 10, 2026')

    await wrapper.find('[data-testid="payables-bills-more"]').trigger('click')
    await flushPromises()
    expect(mockList).toHaveBeenLastCalledWith({ status: 'paid', paid_from: '2026-09-01', paid_to: '2026-09-30' }, 2, 50)
    expect(wrapper.findAll('tr[data-testid^="payables-bill-"]').map(r => r.attributes('data-testid')))
      .toEqual(['payables-bill-p2', 'payables-bill-p1'])
    expect(wrapper.find('[data-testid="payables-bills-more"]').exists()).toBe(false)
  })

  it('in History, says when no bill was paid in the period', async () => {
    mockList.mockResolvedValueOnce({ expenses: [], total: 0 })
    const wrapper = await mountPanel({ mode: 'paid' })
    expect(wrapper.find('[data-testid="payables-bills-empty"]').exists()).toBe(true)
  })

  it('stays out of the way when there is nothing to pay', async () => {
    mockList.mockResolvedValueOnce({ expenses: [], total: 0 })
    const wrapper = await mountPanel()
    expect(wrapper.find('[data-testid="payables-bills"]').exists()).toBe(false)
  })
})
