/**
 * VendorPayablesCard — Phase 11 unit tests
 */

import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import type { VendorAgingReport } from '../../../types/expense'

// ---------------------------------------------------------------------------
// Mock the API client
// ---------------------------------------------------------------------------

const mockReport: VendorAgingReport = {
  current: { amount: 100000, amount_major: 1000, currency: 'XOF' },
  days_31_60: { amount: 50000, amount_major: 500, currency: 'XOF' },
  days_61_90: { amount: 25000, amount_major: 250, currency: 'XOF' },
  days_90_plus: { amount: 10000, amount_major: 100, currency: 'XOF' },
  total: { amount: 185000, amount_major: 1850, currency: 'XOF' },
  by_vendor: [
    {
      vendor_id: 'v-1',
      vendor_name: 'Acme Plumbing',
      balance: { amount: 100000, amount_major: 1000, currency: 'XOF' },
      oldest_entry_age_days: 15,
    },
    {
      vendor_id: 'v-2',
      vendor_name: 'Delta Electric',
      balance: { amount: 85000, amount_major: 850, currency: 'XOF' },
      oldest_entry_age_days: 45,
    },
  ],
}

vi.mock('@/services/apiClient', () => ({
  createApiClient: vi.fn(() => ({
    get: vi.fn().mockResolvedValue({
      data: { success: true, data: mockReport, message: 'OK' },
    }),
  })),
  handleApiResponse: vi.fn((response: any) => response.data.data),
}))

// ---------------------------------------------------------------------------
// i18n stub
// ---------------------------------------------------------------------------

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  messages: {
    en: {
      dashboard: {
        phase11: {
          vendorPayables: {
            title: 'Vendor Payables',
            subtitle: 'Outstanding payables aging report',
            current: 'Current (0-30 days)',
            days31to60: '31-60 days',
            days61to90: '61-90 days',
            days90plus: '90+ days',
            total: 'Total Outstanding',
            topVendors: 'Top Vendors',
            noData: 'No outstanding payables',
            loading: 'Loading...',
            errorLoading: 'Failed to load vendor payables',
          },
        },
      },
    },
  },
})

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

describe('VendorPayablesCard', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('renders card title', async () => {
    const { default: VendorPayablesCard } = await import('../VendorPayablesCard.vue')
    const wrapper = mount(VendorPayablesCard, {
      global: { plugins: [i18n] },
    })
    expect(wrapper.text()).toContain('Vendor Payables')
  })

  it('hides loading skeleton after API resolves', async () => {
    const { default: VendorPayablesCard } = await import('../VendorPayablesCard.vue')
    const wrapper = mount(VendorPayablesCard, {
      global: { plugins: [i18n] },
    })
    await flushPromises()
    expect(wrapper.find('.animate-pulse').exists()).toBe(false)
  })

  it('renders aging buckets after API resolves', async () => {
    const { default: VendorPayablesCard } = await import('../VendorPayablesCard.vue')
    const wrapper = mount(VendorPayablesCard, {
      global: { plugins: [i18n] },
    })
    await flushPromises()

    expect(wrapper.find('.animate-pulse').exists()).toBe(false)
    // Total outstanding currency
    expect(wrapper.text()).toContain('CFA')
    // Bucket labels
    expect(wrapper.text()).toContain('Current (0-30 days)')
    expect(wrapper.text()).toContain('31-60 days')
  })

  it('lists top vendors', async () => {
    const { default: VendorPayablesCard } = await import('../VendorPayablesCard.vue')
    const wrapper = mount(VendorPayablesCard, {
      global: { plugins: [i18n] },
    })
    await flushPromises()

    expect(wrapper.text()).toContain('Acme Plumbing')
    expect(wrapper.text()).toContain('Delta Electric')
  })

  it('shows error message on API failure', async () => {
    const { createApiClient } = await import('@/services/apiClient')
    ;(createApiClient as ReturnType<typeof vi.fn>).mockReturnValueOnce({
      get: vi.fn().mockRejectedValue(new Error('Timeout')),
    })

    const { default: VendorPayablesCard } = await import('../VendorPayablesCard.vue')
    const wrapper = mount(VendorPayablesCard, {
      global: { plugins: [i18n] },
    })
    await flushPromises()

    expect(wrapper.text()).toContain('Failed to load vendor payables')
  })

  it('shows no-data message when total is zero', async () => {
    const { createApiClient, handleApiResponse } = await import('@/services/apiClient')
    ;(createApiClient as ReturnType<typeof vi.fn>).mockReturnValueOnce({
      get: vi.fn().mockResolvedValue({
        data: {
          success: true,
          data: { ...mockReport, total: { amount: 0, amount_major: 0, currency: 'XOF' } },
        },
      }),
    })
    ;(handleApiResponse as ReturnType<typeof vi.fn>).mockReturnValueOnce(
      { ...mockReport, total: { amount: 0, amount_major: 0, currency: 'XOF' } }
    )

    const { default: VendorPayablesCard } = await import('../VendorPayablesCard.vue')
    const wrapper = mount(VendorPayablesCard, {
      global: { plugins: [i18n] },
    })
    await flushPromises()

    expect(wrapper.text()).toContain('No outstanding payables')
  })
})
