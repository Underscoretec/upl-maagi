/**
 * AdvanceExposureCard — Phase 11 unit tests
 */

import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import type { AdvanceExposureSummary } from '../../../types/expense'

// ---------------------------------------------------------------------------
// Mock the API client
// ---------------------------------------------------------------------------

const mockSummary: AdvanceExposureSummary = {
  total_outstanding: { amount: 500000, amount_major: 5000, currency: 'XOF' },
  advance_count: 4,
  aging_buckets: {
    bucket_0_30: { amount: 200000, amount_major: 2000, currency: 'XOF' },
    bucket_31_60: { amount: 150000, amount_major: 1500, currency: 'XOF' },
    bucket_61_90: { amount: 100000, amount_major: 1000, currency: 'XOF' },
    bucket_90_plus: { amount: 50000, amount_major: 500, currency: 'XOF' },
  },
  top_owners_by_balance: [
    {
      owner_id: 'a1b2c3d4-e5f6-7890-abcd-ef1234567890',
      total_amount: { amount: 200000, amount_major: 2000, currency: 'XOF' },
      count: 2,
    },
    {
      owner_id: 'b2c3d4e5-f6a7-8901-bcde-f01234567891',
      total_amount: { amount: 150000, amount_major: 1500, currency: 'XOF' },
      count: 1,
    },
  ],
}

vi.mock('@/services/apiClient', () => ({
  createApiClient: vi.fn(() => ({
    get: vi.fn().mockResolvedValue({
      data: { success: true, data: mockSummary, message: 'OK' },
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
          advanceExposure: {
            title: 'Advance Exposure',
            subtitle: 'Outstanding owner advance balances',
            totalOutstanding: 'Total Outstanding',
            advanceCount: 'Active Advances',
            bucket0to30: '0-30 days',
            bucket31to60: '31-60 days',
            bucket61to90: '61-90 days',
            bucket90plus: '90+ days',
            topOwners: 'Top Owners by Balance',
            noData: 'No outstanding advances',
            loading: 'Loading...',
            errorLoading: 'Failed to load advance exposure',
          },
        },
      },
    },
  },
})

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

describe('AdvanceExposureCard', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('renders card title', async () => {
    const { default: AdvanceExposureCard } = await import('../AdvanceExposureCard.vue')
    const wrapper = mount(AdvanceExposureCard, {
      global: { plugins: [i18n] },
    })
    expect(wrapper.text()).toContain('Advance Exposure')
  })

  it('hides loading skeleton after API resolves', async () => {
    const { default: AdvanceExposureCard } = await import('../AdvanceExposureCard.vue')
    const wrapper = mount(AdvanceExposureCard, {
      global: { plugins: [i18n] },
    })
    await flushPromises()
    expect(wrapper.find('.animate-pulse').exists()).toBe(false)
  })

  it('renders total outstanding and advance count after API resolves', async () => {
    const { default: AdvanceExposureCard } = await import('../AdvanceExposureCard.vue')
    const wrapper = mount(AdvanceExposureCard, {
      global: { plugins: [i18n] },
    })
    await flushPromises()

    expect(wrapper.find('.animate-pulse').exists()).toBe(false)
    // Currency present
    expect(wrapper.text()).toContain('CFA')
    // Advance count
    expect(wrapper.text()).toContain('4')
  })

  it('renders aging buckets', async () => {
    const { default: AdvanceExposureCard } = await import('../AdvanceExposureCard.vue')
    const wrapper = mount(AdvanceExposureCard, {
      global: { plugins: [i18n] },
    })
    await flushPromises()

    expect(wrapper.text()).toContain('0-30 days')
    expect(wrapper.text()).toContain('31-60 days')
    expect(wrapper.text()).toContain('90+ days')
  })

  it('shows top owners list', async () => {
    const { default: AdvanceExposureCard } = await import('../AdvanceExposureCard.vue')
    const wrapper = mount(AdvanceExposureCard, {
      global: { plugins: [i18n] },
    })
    await flushPromises()

    expect(wrapper.text()).toContain('Top Owners by Balance')
    // Owner ID truncation (first 8 chars)
    expect(wrapper.text()).toContain('a1b2c3d4')
  })

  it('shows no-data message when advance count is zero', async () => {
    const { createApiClient, handleApiResponse } = await import('@/services/apiClient')
    const zeroSummary: AdvanceExposureSummary = {
      ...mockSummary,
      advance_count: 0,
      total_outstanding: { amount: 0, amount_major: 0, currency: 'XOF' },
    }
    ;(createApiClient as ReturnType<typeof vi.fn>).mockReturnValueOnce({
      get: vi.fn().mockResolvedValue({ data: { success: true, data: zeroSummary } }),
    })
    ;(handleApiResponse as ReturnType<typeof vi.fn>).mockReturnValueOnce(zeroSummary)

    const { default: AdvanceExposureCard } = await import('../AdvanceExposureCard.vue')
    const wrapper = mount(AdvanceExposureCard, {
      global: { plugins: [i18n] },
    })
    await flushPromises()

    expect(wrapper.text()).toContain('No outstanding advances')
  })

  it('shows error message on API failure', async () => {
    const { createApiClient } = await import('@/services/apiClient')
    ;(createApiClient as ReturnType<typeof vi.fn>).mockReturnValueOnce({
      get: vi.fn().mockRejectedValue(new Error('Server error')),
    })

    const { default: AdvanceExposureCard } = await import('../AdvanceExposureCard.vue')
    const wrapper = mount(AdvanceExposureCard, {
      global: { plugins: [i18n] },
    })
    await flushPromises()

    expect(wrapper.text()).toContain('Failed to load advance exposure')
  })
})
