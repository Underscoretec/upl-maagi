/**
 * New advance, owner step: owners with what they have available and what is still to recover
 * from earlier advances; an owner who owes the agency cannot be chosen.
 */
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import NewAdvanceOwnerPicker from '../NewAdvanceOwnerPicker.vue'

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (key: string, params?: Record<string, unknown>) => (params ? `${key} ${JSON.stringify(params)}` : key) }),
}))

const mockFundsList = vi.fn()
vi.mock('@/services/ownerFundsApi', () => ({ ownerFundsApi: { list: (...a: unknown[]) => mockFundsList(...a) } }))
const mockListAll = vi.fn()
vi.mock('@/services/ownerAdvanceApi', () => ({ ownerAdvanceApi: { listAll: (...a: unknown[]) => mockListAll(...a) } }))

function owner(id: string, name: string, available: number, status = 'ready', balance = available) {
  return { ownerId: id, ownerName: name, ownerCode: '', currency: 'XOF', propertyCount: 1, available, balance, deferred: 0, inProgress: 0, notCleared: 0, status }
}
function advance(ownerId: string, outstanding: number) {
  return { id: `a-${ownerId}-${outstanding}`, owner_id: ownerId, outstanding_amount: { amount: outstanding, amount_major: outstanding, currency: 'XOF' } }
}

function mountIt() {
  return mount(NewAdvanceOwnerPicker, { global: { stubs: { RouterLink: { template: '<a><slot /></a>' } } } })
}

describe('NewAdvanceOwnerPicker', () => {
  beforeEach(() => {
    mockFundsList.mockReset().mockResolvedValue({ owners: [
      owner('o3', 'Akpes Nia', 0, 'owes_agency', -230000),
      owner('o2', 'Christelle Adjo', 120000),
      owner('o1', 'Bamba Koffi', 40000),
    ] })
    mockListAll.mockReset().mockImplementation(({ status }: { status: string }) => Promise.resolve(
      status === 'disbursed'
        ? { items: [advance('o1', 50000)], total: 1 }
        : { items: [advance('o1', 20000)], total: 1 },
    ))
  })

  it('lists owners by name, those who owe the agency last, with what is still to recover', async () => {
    const w = mountIt()
    await flushPromises()
    const ids = w.findAll('[data-testid^="new-advance-owner-"]').map(b => b.attributes('data-testid'))
    expect(ids).toEqual(['new-advance-owner-o1', 'new-advance-owner-o2', 'new-advance-owner-o3'])
    expect(mockListAll).toHaveBeenCalledWith({ status: 'disbursed', page: 1, limit: 100 })
    expect(mockListAll).toHaveBeenCalledWith({ status: 'partially_recouped', page: 1, limit: 100 })
    expect(w.find('[data-testid="new-advance-to-recover-o1"]').text()).toContain('70')
    expect(w.find('[data-testid="new-advance-to-recover-o2"]').exists()).toBe(false)
    expect(w.find('[data-testid="new-advance-payout-hint"]').exists()).toBe(true)
  })

  it('hands back the owner chosen, never one who owes the agency', async () => {
    const w = mountIt()
    await flushPromises()
    await w.find('[data-testid="new-advance-owner-o3"]').trigger('click')
    expect(w.emitted('chosen')).toBeUndefined()
    await w.find('[data-testid="new-advance-owner-o2"]').trigger('click')
    expect(w.emitted('chosen')?.[0]).toEqual([{ ownerId: 'o2', currency: 'XOF' }])
  })

  it('filters by name', async () => {
    const w = mountIt()
    await flushPromises()
    await w.find('[data-testid="new-advance-search"]').setValue('christelle')
    expect(w.findAll('[data-testid^="new-advance-owner-"]')).toHaveLength(1)
  })

  it('says so when the owners cannot be loaded', async () => {
    mockFundsList.mockReset().mockRejectedValue(new Error('down'))
    const w = mountIt()
    await flushPromises()
    expect(w.find('[role="alert"]').exists()).toBe(true)
  })
})
