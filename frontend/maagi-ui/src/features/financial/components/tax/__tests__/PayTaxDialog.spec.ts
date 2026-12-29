import { describe, it, expect, vi, beforeEach } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import enPaymentCenter from '@/locales/enhanced/en/paymentCenter.json'
import type { PayableInstalment } from '@/services/taxPaymentApi'

const mockList = vi.fn()
vi.mock('@/services/taxPaymentApi', () => ({ listPayableInstalments: (...a: unknown[]) => mockList(...a) }))
const mockAuthority = vi.fn()
vi.mock('@/services/propertyTaxApi', () => ({ default: { getTaxAuthority: (...a: unknown[]) => mockAuthority(...a) } }))
const mockCreate = vi.fn()
vi.mock('@/services/disbursementApi', () => ({ disbursementApi: { create: (...a: unknown[]) => mockCreate(...a) } }))
const toast = { success: vi.fn(), error: vi.fn(), warning: vi.fn(), info: vi.fn() }
vi.mock('@/composables/useToast', () => ({ useToast: () => toast }))

import PayTaxDialog from '../PayTaxDialog.vue'

const m = (amount: number) => ({ amount, currency: 'XOF' })
function inst(id: string, over: Record<string, unknown> = {}): PayableInstalment {
  return {
    id, dossier_id: 'd1', number: 2, due_date: '2026-12-31T00:00:00Z', status: 'due',
    amount: m(100000), paid: m(0), outstanding: m(100000), asset_label: 'Villa A',
    taxpayer: { owner_id: 'o1', name: 'Adjo Christelle', salutation: '' },
    fiscal_year: 2026, accounting_post: 'PC-SUD', allocated: m(0), payable: m(100000),
    reserve_available: m(150000), reserve_committed: m(0), proposed_from_reserve: m(100000), shortfall: m(0),
    ...over,
  } as PayableInstalment
}

function mountDialog() {
  const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { paymentCenter: enPaymentCenter } } })
  return mount(PayTaxDialog, {
    props: { open: true },
    global: {
      plugins: [i18n],
      stubs: { Teleport: true, SelectMenu: { template: '<div />' } },
    },
  })
}
const find = (w: VueWrapper, id: string) => w.find(`[data-testid="${id}"]`)

describe('PayTaxDialog', () => {
  beforeEach(() => {
    mockList.mockReset()
    mockCreate.mockReset().mockResolvedValue({ id: 'disb-1' })
    toast.success.mockReset()
    mockAuthority.mockReset().mockResolvedValue({
      name: { en: 'General Tax Directorate' }, short_name: { en: 'DGI' }, tax_centres: [], payee_id: 'authority-payee',
      accounting_posts: [{ code: 'PC-SUD', name: 'Abidjan Sud', payee_id: 'post-sud' }],
    })
  })

  it('shows an empty state when nothing is payable', async () => {
    mockList.mockResolvedValue([])
    const w = mountDialog()
    await flushPromises()
    expect(find(w, 'pay-tax-empty').exists()).toBe(true)
    expect(find(w, 'pay-tax-submit').exists()).toBe(false)
  })

  it('groups by accounting post, ticks soon-due rows and posts the allocations', async () => {
    mockList.mockResolvedValue([inst('i1'), inst('i2', { accounting_post: '', number: 3, due_date: '2027-06-01T00:00:00Z' })])
    const w = mountDialog()
    await flushPromises()
    expect(find(w, 'pay-tax-group-PC-SUD').text()).toContain('Abidjan Sud')
    expect(find(w, 'pay-tax-group-authority').text()).toContain('DGI')
    // The far-off instalment is not ticked by default.
    expect((find(w, 'pay-tax-tick-i2').element as HTMLInputElement).checked).toBe(false)
    expect(find(w, 'pay-tax-submit').attributes('disabled')).toBeUndefined()
    await find(w, 'pay-tax-submit').trigger('click')
    await flushPromises()
    expect(mockCreate).toHaveBeenCalledTimes(1)
    expect(mockCreate).toHaveBeenCalledWith(expect.objectContaining({
      payeeType: 'tax_authority', payeeId: 'post-sud', accountingPost: 'PC-SUD', method: 'bank_transfer',
      amount: { amount: 100000, currency: 'XOF' },
      taxAllocations: [{ obligation_id: 'i1', from_reserve: 100000, advance: 0 }],
    }))
    expect(toast.success).toHaveBeenCalled()
    expect(w.emitted('created')?.[0]).toEqual([1])
    expect(w.emitted('update:open')?.[0]).toEqual([false])
  })

  it('disables submit while an owner is over the reserve and lets the agency cap to it', async () => {
    mockList.mockResolvedValue([inst('i1', { reserve_available: m(60000) })])
    const w = mountDialog()
    await flushPromises()
    expect(find(w, 'pay-tax-shortfall-o1').exists()).toBe(true)
    expect(find(w, 'pay-tax-submit').attributes('disabled')).toBeDefined()
    await find(w, 'pay-tax-use-reserve').trigger('click')
    await flushPromises()
    expect(find(w, 'pay-tax-shortfall-o1').exists()).toBe(false)
    expect(find(w, 'pay-tax-submit').attributes('disabled')).toBeUndefined()
    await find(w, 'pay-tax-submit').trigger('click')
    await flushPromises()
    expect(mockCreate.mock.calls[0][0].taxAllocations).toEqual([{ obligation_id: 'i1', from_reserve: 60000, advance: 0 }])
  })

  it('lets the agency advance an owner\'s shortfall', async () => {
    mockList.mockResolvedValue([inst('i1', { reserve_available: m(60000) })])
    const w = mountDialog()
    await flushPromises()
    expect(find(w, 'pay-tax-submit').attributes('disabled')).toBeDefined()
    await find(w, 'pay-tax-advance-o1').setValue(true)
    await flushPromises()
    expect(find(w, 'pay-tax-advance-note').exists()).toBe(true)
    expect(find(w, 'pay-tax-submit').attributes('disabled')).toBeUndefined()
    await find(w, 'pay-tax-submit').trigger('click')
    await flushPromises()
    expect(mockCreate.mock.calls[0][0].taxAllocations).toEqual([{ obligation_id: 'i1', from_reserve: 60000, advance: 40000 }])
    expect(mockCreate.mock.calls[0][0].amount).toEqual({ amount: 100000, currency: 'XOF' })
  })

  it('keeps the dialog open and shows a sentence, not the code, when the server refuses', async () => {
    mockList.mockResolvedValue([inst('i1')])
    mockCreate.mockRejectedValue({ code: 'TAX_PAYMENT_RESERVE_INSUFFICIENT' })
    const w = mountDialog()
    await flushPromises()
    await find(w, 'pay-tax-submit').trigger('click')
    await flushPromises()
    const text = find(w, 'pay-tax-error').text()
    expect(text).toBe(enPaymentCenter.errors.TAX_PAYMENT_RESERVE_INSUFFICIENT)
    expect(text).not.toContain('TAX_PAYMENT')
    expect(w.emitted('update:open')).toBeFalsy()
  })
})
