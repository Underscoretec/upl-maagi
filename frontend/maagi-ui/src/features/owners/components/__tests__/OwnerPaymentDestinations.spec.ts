/**
 * OwnerPaymentDestinations.spec.ts
 *
 * Covers:
 *  - Renders empty state when store has no destinations
 *  - Renders one row per destination
 *  - Add submits via store.create with correct shape
 *  - Verify / Edit / Delete fire expected store actions
 */

import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import OwnerPaymentDestinations from '../OwnerPaymentDestinations.vue'
import type { PaymentDestination } from '@/services/paymentDestinationApi'

// ─── Mocks ────────────────────────────────────────────────────────────────────

const mockCreate = vi.fn().mockResolvedValue(null)
const mockVerify = vi.fn().mockResolvedValue(null)
const mockSoftDelete = vi.fn().mockResolvedValue(true)
const mockFetchForPayee = vi.fn().mockResolvedValue(undefined)
const mockUpdate = vi.fn().mockResolvedValue(null)
let mockDestinations: PaymentDestination[] = []

const mockDestinationsStore = {
  loading: false,
  error: null as string | null,
  fetchForPayee: mockFetchForPayee,
  getForPayee: vi.fn(() => mockDestinations),
  create: mockCreate,
  update: mockUpdate,
  verify: mockVerify,
  softDelete: mockSoftDelete,
  clearError: vi.fn(),
  destinationsByPayee: new Map(),
}

vi.mock('@/stores/paymentDestinations', () => ({
  usePaymentDestinationsStore: () => mockDestinationsStore,
  payeeKey: (type: string, id: string) => `${type}:${id}`,
}))

vi.mock('@/features/financial/components/disbursements/DestinationKindForm.vue', () => ({
  default: { template: '<div data-testid="dest-kind-form" />', props: ['modelValue'], emits: ['update:modelValue'] },
}))

// ─── Helpers ──────────────────────────────────────────────────────────────────

function makeDestination(overrides: Partial<PaymentDestination> = {}): PaymentDestination {
  return {
    id: 'dest-1',
    tenantId: 't1',
    payeeType: 'owner',
    payeeId: 'owner-1',
    destinationKind: 'bank_account',
    displayLabel: 'Main Account',
    isPrimary: false,
    isVerified: false,
    verificationMethod: null,
    verifiedAt: null,
    details: { bank_name: 'BNI', account_number: '1234' },
    active: true,
    createdAt: new Date().toISOString(),
    updatedAt: new Date().toISOString(),
    ...overrides,
  }
}

function mountPanel(ownerId = 'owner-1') {
  return mount(OwnerPaymentDestinations, {
    props: { ownerId },
    global: {
      plugins: [createPinia()],
    },
  })
}

// ─── Tests ────────────────────────────────────────────────────────────────────

describe('OwnerPaymentDestinations', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    mockDestinations = []
    mockCreate.mockReset()
    mockVerify.mockReset()
    mockSoftDelete.mockReset()
    mockFetchForPayee.mockReset().mockResolvedValue(undefined)
    mockUpdate.mockReset()
    mockDestinationsStore.error = null
  })

  it('calls fetchForPayee on mount', async () => {
    mountPanel()
    await new Promise(resolve => setTimeout(resolve, 10))
    expect(mockFetchForPayee).toHaveBeenCalledWith('owner', 'owner-1')
  })

  it('renders empty state when no destinations', async () => {
    mockDestinationsStore.getForPayee.mockReturnValue([])
    const wrapper = mountPanel()
    await wrapper.vm.$nextTick()
    expect(wrapper.find('[data-testid="empty-state"]').exists()).toBe(true)
  })

  it('renders one row per destination', async () => {
    const destinations = [
      makeDestination({ id: 'dest-1', displayLabel: 'Account A' }),
      makeDestination({ id: 'dest-2', displayLabel: 'Account B', destinationKind: 'mobile_money' }),
    ]
    mockDestinationsStore.getForPayee.mockReturnValue(destinations)
    const wrapper = mountPanel()
    await wrapper.vm.$nextTick()

    const rows = wrapper.findAll('[data-testid^="destination-row-"]')
    expect(rows).toHaveLength(2)
  })

  it('renders primary and verified badges', async () => {
    mockDestinationsStore.getForPayee.mockReturnValue([
      makeDestination({ id: 'dest-1', isPrimary: true, isVerified: true }),
    ])
    const wrapper = mountPanel()
    await wrapper.vm.$nextTick()

    // Primary and verified badges are present via data-testid (i18n keys resolve async)
    expect(wrapper.find('[data-testid="badge-primary-dest-1"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="badge-verified-dest-1"]').exists()).toBe(true)
  })

  it('clicking Add destination button shows the form', async () => {
    mockDestinationsStore.getForPayee.mockReturnValue([])
    const wrapper = mountPanel()
    await wrapper.vm.$nextTick()

    const addBtn = wrapper.find('[data-testid="add-destination-btn"]')
    await addBtn.trigger('click')

    expect(wrapper.find('[data-testid="destination-form"]').exists()).toBe(true)
  })

  it('submitting the add form calls store.create with correct shape', async () => {
    mockDestinationsStore.getForPayee.mockReturnValue([])
    const wrapper = mountPanel()
    await wrapper.vm.$nextTick()

    await wrapper.find('[data-testid="add-destination-btn"]').trigger('click')
    await wrapper.vm.$nextTick()

    const submitBtn = wrapper.find('[data-testid="submit-destination-btn"]')
    await submitBtn.trigger('click')

    expect(mockCreate).toHaveBeenCalledWith(
      expect.objectContaining({
        payeeType: 'owner',
        payeeId: 'owner-1',
      })
    )
  })

  it('clicking verify button calls store.verify', async () => {
    const dest = makeDestination({ id: 'dest-v', isVerified: false })
    mockDestinationsStore.getForPayee.mockReturnValue([dest])
    const wrapper = mountPanel()
    await wrapper.vm.$nextTick()

    const verifyBtn = wrapper.find('[data-testid="verify-dest-dest-v"]')
    expect(verifyBtn.exists()).toBe(true)
    await verifyBtn.trigger('click')

    expect(mockVerify).toHaveBeenCalledWith('dest-v', 'owner:owner-1', 'manual_review')
  })

  it('clicking delete button calls store.softDelete after confirm', async () => {
    vi.spyOn(window, 'confirm').mockReturnValueOnce(true)
    const dest = makeDestination({ id: 'dest-d' })
    mockDestinationsStore.getForPayee.mockReturnValue([dest])
    const wrapper = mountPanel()
    await wrapper.vm.$nextTick()

    const deleteBtn = wrapper.find('[data-testid="delete-dest-dest-d"]')
    await deleteBtn.trigger('click')

    expect(mockSoftDelete).toHaveBeenCalledWith('dest-d', 'owner:owner-1')
  })

  it('does NOT call store.softDelete if confirm is cancelled', async () => {
    vi.spyOn(window, 'confirm').mockReturnValueOnce(false)
    const dest = makeDestination({ id: 'dest-d' })
    mockDestinationsStore.getForPayee.mockReturnValue([dest])
    const wrapper = mountPanel()
    await wrapper.vm.$nextTick()

    await wrapper.find('[data-testid="delete-dest-dest-d"]').trigger('click')
    expect(mockSoftDelete).not.toHaveBeenCalled()
  })
})
