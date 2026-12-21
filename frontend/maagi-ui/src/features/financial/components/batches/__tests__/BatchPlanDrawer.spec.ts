import { describe, it, expect, vi, beforeEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import enPaymentCenter from '@/locales/enhanced/en/paymentCenter.json'
import type { OwnerFundsSummary } from '@/services/ownerFundsApi'
import type { DisbursementBatch } from '@/services/disbursementBatchesApi'

const mockCreate = vi.fn()
const mockAgencyFunds = vi.fn()
vi.mock('@/services/disbursementBatchesApi', () => ({
  disbursementBatchesApi: {
    create: (...args: unknown[]) => mockCreate(...args),
    agencyFunds: (...args: unknown[]) => mockAgencyFunds(...args),
  },
}))

function owner(id: string, available: number, extra: Partial<OwnerFundsSummary> = {}): OwnerFundsSummary {
  return {
    ownerId: id, accountId: 'a', ownerName: `Owner ${id}`, ownerCode: `P-${id}`, currency: 'XOF', hasPrimaryBank: true,
    periodStart: '', broughtForward: 0, collected: 0, commission: 0, deductions: 0, adjustments: 0, propertyCount: 1,
    balance: available, inProgress: 0, notCleared: 0, deferred: 0, available, status: 'ready', ...extra,
  }
}

const batch = (over: Partial<DisbursementBatch> = {}): DisbursementBatch => ({
  id: 'b1', reference: 'B20261207-01', notes: '', createdAt: '2026-12-07T10:00:00Z', createdByName: 'E2E Admin',
  status: 'awaiting_approval', hasIssues: true, currency: 'XOF', total: 900000, fromFundsTotal: 828000, advanceTotal: 76000,
  rowsTotal: 3, rowsFailed: 1, rowsAwaitingApproval: 1, rowsAdvanceRejected: 0, rowsPaid: 0, rowsStopped: 0,
  rows: [{ id: 'r3', ownerId: 'c', ownerName: 'Owner c', currency: 'XOF', amount: 90000, fromFunds: 90000, advance: 0, method: 'cash', state: 'failed', errorCode: 'insufficient_funds', disbursementId: null, disbursementStatus: '', advanceId: null, advanceStatus: '' }],
  ...over,
})

async function mountDrawer(owners: OwnerFundsSummary[]) {
  const { default: BatchPlanDrawer } = await import('../BatchPlanDrawer.vue')
  const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { paymentCenter: enPaymentCenter } } })
  const wrapper = mount(BatchPlanDrawer, {
    props: { modelValue: true, owners },
    global: { plugins: [i18n], stubs: { Teleport: true, Transition: { template: '<div><slot /></div>' } } },
  })
  await flushPromises()
  return wrapper
}

describe('BatchPlanDrawer', () => {
  beforeEach(() => {
    mockCreate.mockReset().mockResolvedValue(batch())
    mockAgencyFunds.mockReset().mockResolvedValue({ currency: 'XOF', agencyFunds: 100000, advancesOutstanding: 0, approvedUnpaid: 0, available: 100000, awaitingApproval: 0 })
  })

  it('starts each owner at what they have available, with no advance', async () => {
    const wrapper = await mountDrawer([owner('a', 504000), owner('b', 324000), owner('z', 0), owner('d', -40000, { balance: -40000 })])
    expect(wrapper.findAll('[data-testid^="batch-plan-row-"]')).toHaveLength(3) // the owner who owes the agency is left out
    expect((wrapper.find('[data-testid="batch-plan-amount-a"]').element as HTMLInputElement).value).toBe('504000')
    expect(wrapper.find('[data-testid="batch-plan-advances"]').text()).toMatch(/^0/)
    expect(wrapper.find('[data-testid="batch-plan-agency-funds"]').exists()).toBe(false)
  })

  it('pays an owner with nothing available by an agency advance', async () => {
    const wrapper = await mountDrawer([owner('z', 0)])
    expect((wrapper.find('[data-testid="batch-plan-amount-z"]').element as HTMLInputElement).value).toBe('0')
    expect(wrapper.find('[data-testid="batch-plan-nothing-z"]').text()).toContain('agency advance')
    expect(wrapper.find('[data-testid="batch-plan-submit"]').attributes('disabled')).toBeDefined()

    await wrapper.find('[data-testid="batch-plan-amount-z"]').setValue(50000)
    expect(wrapper.find('[data-testid="batch-plan-advance-z"]').text()).toMatch(/50.000/)
    expect(wrapper.find('[data-testid="batch-plan-nothing-z"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="batch-plan-submit"]').attributes('disabled')).toBeUndefined()
    await wrapper.find('[data-testid="batch-plan-submit"]').trigger('click')
    expect(mockCreate).toHaveBeenCalledWith([{ ownerId: 'z', amount: 50000, advance: 50000, method: 'bank_transfer' }], 'XOF', '')
  })

  it('turns an amount above Available into an agency advance and shows agency funds before and after', async () => {
    const wrapper = await mountDrawer([owner('a', 504000), owner('b', 324000)])
    await wrapper.find('[data-testid="batch-plan-amount-b"]').setValue(400000)

    expect(wrapper.find('[data-testid="batch-plan-advance-b"]').text()).toContain('76')
    expect(wrapper.find('[data-testid="batch-plan-from-funds"]').text()).toMatch(/828/)
    expect(wrapper.find('[data-testid="batch-plan-advances"]').text()).toMatch(/76/)
    expect(wrapper.find('[data-testid="batch-plan-agency-funds"]').text()).toMatch(/100.*24/)
    expect(wrapper.find('[data-testid="batch-plan-agency-short"]').exists()).toBe(false)

    await wrapper.find('[data-testid="batch-plan-amount-b"]').setValue(500000)
    expect(wrapper.find('[data-testid="batch-plan-agency-short"]').exists()).toBe(true)

    await wrapper.find('[data-testid="batch-plan-pay-available-b"]').trigger('click')
    expect(wrapper.find('[data-testid="batch-plan-advance-b"]').exists()).toBe(false)
  })

  it('defers an owner out of the batch', async () => {
    const wrapper = await mountDrawer([owner('a', 504000), owner('b', 324000)])
    await wrapper.find('[data-testid="batch-plan-defer-a"]').trigger('click')
    expect(wrapper.findAll('[data-testid^="batch-plan-row-"]')).toHaveLength(1)
  })

  it('warns when a bank transfer has no bank details', async () => {
    const wrapper = await mountDrawer([owner('a', 504000, { hasPrimaryBank: false })])
    expect(wrapper.find('[data-testid="batch-plan-nobank-a"]').exists()).toBe(false) // defaults to mobile money
    await wrapper.find('[data-testid="batch-plan-method-a"]').setValue('bank_transfer')
    expect(wrapper.find('[data-testid="batch-plan-nobank-a"]').exists()).toBe(true)
  })

  it('prepares the batch and reports rows that could not be added', async () => {
    const wrapper = await mountDrawer([owner('a', 504000), owner('b', 324000)])
    await wrapper.find('[data-testid="batch-plan-amount-b"]').setValue(400000)
    await wrapper.find('[data-testid="batch-plan-submit"]').trigger('click')
    await flushPromises()

    expect(mockCreate).toHaveBeenCalledWith(
      [{ ownerId: 'a', amount: 504000, advance: 0, method: 'bank_transfer' }, { ownerId: 'b', amount: 400000, advance: 76000, method: 'bank_transfer' }],
      'XOF',
      '',
    )
    const result = wrapper.find('[data-testid="batch-plan-result"]')
    expect(result.text()).toContain('B20261207-01')
    expect(result.text()).toContain('1 advance waits for the agency owner')
    expect(wrapper.find('[data-testid="batch-plan-failed"]').text()).toContain("The owner's available funds changed")
    expect(wrapper.emitted('created')).toHaveLength(1)

    await wrapper.find('[data-testid="batch-plan-view"]').trigger('click')
    expect(wrapper.emitted('view')?.[0]?.[0]).toMatchObject({ id: 'b1' })
  })

  it('explains a refused batch', async () => {
    mockCreate.mockRejectedValueOnce(Object.assign(new Error('Bad Request'), { code: 'batch_owner_owes_agency' }))
    const wrapper = await mountDrawer([owner('a', 504000)])
    await wrapper.find('[data-testid="batch-plan-submit"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="batch-plan-error"]').text()).toBe('An owner in the batch owes the agency.')
  })
})
