/**
 * Owner advances page: New advance (for whoever may create advances) picks an owner, then opens the
 * owner page's advance dialog; once recorded, the list is refreshed. Old links to the review tab go
 * to Payment Center › Approvals and exceptions.
 */
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import OwnerAdvancesListView from '../OwnerAdvancesListView.vue'

const mockCan = vi.fn()
vi.mock('@/composables/useRolePermissions', () => ({ useRolePermissions: () => ({ hasPermission: (...a: unknown[]) => mockCan(...a) }) }))
const route = { query: {} as Record<string, string> }
const mockReplace = vi.fn()
vi.mock('vue-router', () => ({ useRoute: () => route, useRouter: () => ({ replace: mockReplace }) }))

const reload = vi.fn().mockResolvedValue(undefined)

function mountIt() {
  return mount(OwnerAdvancesListView, {
    global: {
      stubs: {
        AdvancesTab: { template: '<div data-testid="advances-tab" />', setup: () => ({ reload }), expose: ['reload'] },
        NewAdvanceOwnerPicker: { template: '<button data-testid="pick" @click="$emit(\'chosen\', { ownerId: \'o2\', currency: \'XOF\' })" />' },
        RecordAdvanceDialog: { props: ['ownerId', 'currency'], template: '<button data-testid="record" :data-owner="ownerId" @click="$emit(\'created\', {})" />' },
      },
    },
  })
}

describe('OwnerAdvancesListView', () => {
  beforeEach(() => {
    mockCan.mockReset().mockReturnValue(true)
    route.query = {}
    mockReplace.mockClear()
    reload.mockClear()
  })

  it('has no New advance button without the right to create advances', async () => {
    mockCan.mockReturnValue(false)
    const w = mountIt()
    await flushPromises()
    expect(w.find('[data-testid="new-advance-btn"]').exists()).toBe(false)
  })

  it('picks the owner, opens the advance dialog for them, and refreshes once recorded', async () => {
    const w = mountIt()
    await flushPromises()
    expect(mockCan).toHaveBeenCalledWith('financial', 'create')
    await w.find('[data-testid="new-advance-btn"]').trigger('click')
    await w.find('[data-testid="pick"]').trigger('click')
    expect(w.find('[data-testid="pick"]').exists()).toBe(false)
    expect(w.find('[data-testid="record"]').attributes('data-owner')).toBe('o2')
    await w.find('[data-testid="record"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="record"]').exists()).toBe(false)
    expect(reload).toHaveBeenCalled()
  })

  it('sends an old link to the review tab to Approvals and exceptions', async () => {
    route.query = { tab: 'review' }
    mountIt()
    await flushPromises()
    expect(mockReplace).toHaveBeenCalledWith({ name: 'payment-center', query: { tab: 'approvals' } })
  })
})
