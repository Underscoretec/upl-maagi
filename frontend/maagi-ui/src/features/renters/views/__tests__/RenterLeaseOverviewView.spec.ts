import { describe, it, expect, vi, beforeEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (k: string) => k }) }))
const loadMyLeaseOverviews = vi.fn()
vi.mock('../../composables/leaseOverview', () => ({ loadMyLeaseOverviews: () => loadMyLeaseOverviews() }))

import RenterLeaseOverviewView from '../RenterLeaseOverviewView.vue'

const mountView = () => mount(RenterLeaseOverviewView, { global: { mocks: { $t: (k: string) => k }, stubs: { 'router-link': true } } })

describe('RenterLeaseOverviewView', () => {
  beforeEach(() => vi.clearAllMocks())

  it('shows the renter lease from the renter portal', async () => {
    loadMyLeaseOverviews.mockResolvedValue([
      { id: 'l1', leaseNumber: 'LSE-1', status: 'active', propertyName: 'Modern house', propertyAddress: '100 Main st', unitNumber: 'A1',
        startDate: '2026-05-31', endDate: '2027-05-31', paymentDay: 1, monthlyRent: 100000, currency: 'XOF', daysUntilExpiry: 197 }
    ])
    const w = mountView()
    await flushPromises()
    expect(w.find('[data-testid="lease-property"]').text()).toBe('Modern house')
    expect(w.text()).toContain('LSE-1')
    expect(w.text()).toContain('A1')
    expect(w.find('[data-testid="lease-rent"]').text()).toMatch(/100\s?000/)
    // no invented fee / terms sections
    expect(w.text()).not.toContain('renter.lifecycle.leaseTerms')
  })

  it('shows the empty state without a lease and an error when loading fails', async () => {
    loadMyLeaseOverviews.mockResolvedValue([])
    let w = mountView()
    await flushPromises()
    expect(w.text()).toContain('renter.lifecycle.noActiveLease')
    loadMyLeaseOverviews.mockRejectedValue(new Error('boom'))
    w = mountView()
    await flushPromises()
    expect(w.find('[data-testid="lease-overview-error"]').exists()).toBe(true)
  })
})
