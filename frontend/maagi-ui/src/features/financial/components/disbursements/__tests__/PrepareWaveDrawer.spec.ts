/**
 * PrepareWaveDrawer.spec.ts
 *
 * Covers:
 *  - Loads eligible owner accounts and renders them when the drawer opens
 *  - createWave() calls disbursementStore.create per selected owner
 *  - Mixed outcome: a plain failure increments "failed" only
 *  - A 409 INSUFFICIENT_CLEARED_FUNDS failure is surfaced in the blocked list
 *    (ok/failed counts stay correct; the owner is named with a localized reason)
 *  - A disbursement_cleared_funds_currency_mismatch failure is also surfaced
 */

import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createI18n } from 'vue-i18n'
import PrepareWaveDrawer from '../PrepareWaveDrawer.vue'
import type { OwnerAccount } from '@/types/account'
import enPaymentCenter from '@/locales/enhanced/en/paymentCenter.json'
import commonEn from '@/locales/enhanced/en/common.json'

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  messages: { en: { paymentCenter: enPaymentCenter, common: commonEn } },
})

// ─── Mock stores/services ────────────────────────────────────────────────────

const mockCreate = vi.fn()
const mockDisbursementsStore = {
  create: mockCreate,
  error: null as string | null,
}

vi.mock('@/stores/disbursements', () => ({
  useDisbursementsStore: () => mockDisbursementsStore,
}))

const mockListOwnerAccounts = vi.fn()
vi.mock('@/services/accountApi', () => ({
  accountApi: {
    listOwnerAccounts: (...args: unknown[]) => mockListOwnerAccounts(...args),
  },
}))

// ─── Fixtures ─────────────────────────────────────────────────────────────────

function ownerAccount(overrides: Partial<OwnerAccount>): OwnerAccount {
  return {
    id: overrides.ownerId ?? 'acc-1',
    tenantId: 't1',
    ownerId: 'owner-1',
    ownerName: 'Owner One',
    status: 'active',
    balance: { amount: 100000, currency: 'XOF' },
    currency: 'XOF',
    commissionRate: 0,
    openedAt: '',
    createdAt: '',
    updatedAt: '',
    version: 1,
    ...overrides,
  } as OwnerAccount
}

const OWNER_A = ownerAccount({ ownerId: 'owner-a', ownerName: 'Alice Owner', balance: { amount: 100000, currency: 'XOF' } })
const OWNER_B = ownerAccount({ ownerId: 'owner-b', ownerName: 'Bob Owner', balance: { amount: 50000, currency: 'XOF' } })
const OWNER_C = ownerAccount({ ownerId: 'owner-c', ownerName: 'Carol Owner', balance: { amount: 75000, currency: 'XOF' } })

// ─── Helpers ──────────────────────────────────────────────────────────────────

function mountDrawer(props = {}) {
  return mount(PrepareWaveDrawer, {
    props: {
      modelValue: true,
      ...props,
    },
    global: {
      plugins: [createPinia(), i18n],
      stubs: {
        Teleport: true,
        Transition: { template: '<div><slot /></div>' },
      },
    },
  })
}

async function selectAllAndCreate(wrapper: ReturnType<typeof mountDrawer>) {
  await flushPromises()
  await wrapper.find('[data-testid="wave-check-owner-a"]').trigger('change')
  await wrapper.find('[data-testid="wave-check-owner-b"]').trigger('change')
  await wrapper.find('[data-testid="wave-check-owner-c"]').trigger('change')
  await wrapper.find('[data-testid="wave-create-btn"]').trigger('click')
  await flushPromises()
}

// ─── Tests ────────────────────────────────────────────────────────────────────

describe('PrepareWaveDrawer', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    mockCreate.mockReset()
    mockListOwnerAccounts.mockReset()
    mockDisbursementsStore.error = null
    mockListOwnerAccounts.mockResolvedValue({
      accounts: [OWNER_A, OWNER_B, OWNER_C],
      totalCount: 3,
      page: 1,
      pageSize: 200,
      totalPages: 1,
    })
  })

  it('loads and renders eligible owner candidates when opened', async () => {
    const wrapper = mountDrawer()
    await flushPromises()
    expect(wrapper.find('[data-testid="wave-row-owner-a"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="wave-row-owner-b"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="wave-row-owner-c"]').exists()).toBe(true)
  })

  it('calls disbursementStore.create for each selected owner', async () => {
    mockCreate.mockResolvedValue({ id: 'd1' })
    const wrapper = mountDrawer()
    await selectAllAndCreate(wrapper)

    expect(mockCreate).toHaveBeenCalledTimes(3)
    expect(mockCreate).toHaveBeenCalledWith(
      expect.objectContaining({ payeeType: 'owner', payeeId: 'owner-a', method: 'bank_transfer' }),
    )
  })

  it('counts a generic failure as "failed" without adding it to the blocked list', async () => {
    mockCreate
      .mockResolvedValueOnce({ id: 'd1' }) // owner-a: ok
      .mockImplementationOnce(async () => {
        mockDisbursementsStore.error = 'DESTINATION_NOT_FOUND'
        return null
      }) // owner-b: generic failure
      .mockResolvedValueOnce({ id: 'd3' }) // owner-c: ok

    const wrapper = mountDrawer()
    await selectAllAndCreate(wrapper)

    expect(wrapper.find('[data-testid="wave-success"]').text()).toContain('2')
    expect(wrapper.find('[data-testid="wave-blocked-list"]').exists()).toBe(false)
  })

  it('surfaces an INSUFFICIENT_CLEARED_FUNDS failure in the blocked list', async () => {
    mockCreate
      .mockResolvedValueOnce({ id: 'd1' }) // owner-a: ok
      .mockImplementationOnce(async () => {
        mockDisbursementsStore.error = 'INSUFFICIENT_CLEARED_FUNDS'
        return null
      }) // owner-b: blocked by clearance gate
      .mockResolvedValueOnce({ id: 'd3' }) // owner-c: ok

    const wrapper = mountDrawer()
    await selectAllAndCreate(wrapper)

    // ok/failed summary still reflects the raw counts
    const success = wrapper.find('[data-testid="wave-success"]')
    expect(success.exists()).toBe(true)
    expect(success.text()).toContain('2')
    expect(success.text()).toContain('1')

    // Blocked owner is named with a localized reason
    const blockedList = wrapper.find('[data-testid="wave-blocked-list"]')
    expect(blockedList.exists()).toBe(true)
    const blockedRow = wrapper.find('[data-testid="wave-blocked-owner-b"]')
    expect(blockedRow.exists()).toBe(true)
    expect(blockedRow.text()).toContain('Bob Owner')
    expect(blockedRow.text()).toContain('Insufficient cleared funds for this payout')
  })

  it('surfaces a cleared-funds currency mismatch in the blocked list', async () => {
    mockCreate.mockImplementationOnce(async () => {
      mockDisbursementsStore.error = 'disbursement_cleared_funds_currency_mismatch'
      return null
    })
    mockCreate.mockResolvedValueOnce({ id: 'd2' })
    mockCreate.mockResolvedValueOnce({ id: 'd3' })

    const wrapper = mountDrawer()
    await selectAllAndCreate(wrapper)

    const blockedRow = wrapper.find('[data-testid="wave-blocked-owner-a"]')
    expect(blockedRow.exists()).toBe(true)
    expect(blockedRow.text()).toContain('Cleared funds currency does not match the payout currency')
  })

  it('resets the blocked list each time the drawer re-opens', async () => {
    mockCreate.mockImplementationOnce(async () => {
      mockDisbursementsStore.error = 'INSUFFICIENT_CLEARED_FUNDS'
      return null
    })
    const wrapper = mountDrawer()
    await flushPromises()
    await wrapper.find('[data-testid="wave-check-owner-a"]').trigger('change')
    await wrapper.find('[data-testid="wave-create-btn"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="wave-blocked-list"]').exists()).toBe(true)

    // Close then re-open — transient state (including the blocked list) resets
    await wrapper.setProps({ modelValue: false })
    await wrapper.setProps({ modelValue: true })
    await flushPromises()
    expect(wrapper.find('[data-testid="wave-blocked-list"]').exists()).toBe(false)
  })
})
