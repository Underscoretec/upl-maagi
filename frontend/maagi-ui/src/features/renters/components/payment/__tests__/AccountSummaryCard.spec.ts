import { describe, it, expect, beforeEach } from 'vitest'
import { mount } from '@vue/test-utils'
import AccountSummaryCard from '../AccountSummaryCard.vue'
import type { AccountSummary } from '@/types/payments'

// Helper factories
const makeAccountSummary = (overrides: Partial<AccountSummary> = {}): AccountSummary => ({
  current_month_due: 360000,
  current_month_paid: 0,
  total_arrears: 0,
  arrears_count: 0,
  oldest_arrears_date: null,
  total_penalties: 0,
  penalties_count: 0,
  total_outstanding: 0,
  currency: 'XOF',
  ...overrides
})

const mountCard = (accountSummary: AccountSummary) =>
  mount(AccountSummaryCard, {
    props: { accountSummary },
    global: {
      mocks: {
        $t: (key: string, params?: Record<string, any>) => {
          if (params && Object.keys(params).length) {
            return `${key}(${JSON.stringify(params)})`
          }
          return key
        }
      }
    }
  })

describe('AccountSummaryCard', () => {
  describe('up-to-date state (zero outstanding)', () => {
    let wrapper: ReturnType<typeof mountCard>

    beforeEach(() => {
      wrapper = mountCard(makeAccountSummary({ total_outstanding: 0 }))
    })

    it('renders without errors', () => {
      expect(wrapper.exists()).toBe(true)
    })

    it('shows the title key', () => {
      expect(wrapper.text()).toContain('renter.accountSummary.title')
    })

    it('shows the no-outstanding message', () => {
      expect(wrapper.text()).toContain('renter.accountSummary.noOutstanding')
    })

    it('applies green background to the total section', () => {
      const totalSection = wrapper.find('.bg-green-50')
      expect(totalSection.exists()).toBe(true)
    })

    it('does not render arrears row when arrears_count is 0', () => {
      expect(wrapper.text()).not.toContain('renter.accountSummary.arrears')
    })

    it('does not render penalties row when penalties_count is 0', () => {
      expect(wrapper.text()).not.toContain('renter.accountSummary.penalties')
    })
  })

  describe('one month overdue (yellow severity)', () => {
    let wrapper: ReturnType<typeof mountCard>

    beforeEach(() => {
      wrapper = mountCard(makeAccountSummary({
        current_month_due: 360000,
        current_month_paid: 0,
        total_arrears: 360000,
        arrears_count: 1,
        oldest_arrears_date: '2025-01-01',
        total_outstanding: 360000
      }))
    })

    it('applies yellow background to the total section', () => {
      const totalSection = wrapper.find('.bg-yellow-50')
      expect(totalSection.exists()).toBe(true)
    })

    it('renders the arrears row', () => {
      expect(wrapper.text()).toContain('renter.accountSummary.arrears')
    })

    it('renders arrearsCount with count param', () => {
      expect(wrapper.text()).toContain('renter.accountSummary.arrearsCount')
    })

    it('renders oldestArrears with date param', () => {
      expect(wrapper.text()).toContain('renter.accountSummary.oldestArrears')
    })

    it('does not show no-outstanding message', () => {
      expect(wrapper.text()).not.toContain('renter.accountSummary.noOutstanding')
    })
  })

  describe('serious arrears state (red severity)', () => {
    let wrapper: ReturnType<typeof mountCard>

    beforeEach(() => {
      wrapper = mountCard(makeAccountSummary({
        current_month_due: 360000,
        current_month_paid: 0,
        total_arrears: 720000,
        arrears_count: 2,
        oldest_arrears_date: '2024-12-01',
        total_penalties: 15000,
        penalties_count: 1,
        total_outstanding: 735000
      }))
    })

    it('applies red background to the total section', () => {
      const totalSection = wrapper.find('.bg-red-50')
      expect(totalSection.exists()).toBe(true)
    })

    it('renders both arrears and penalties rows', () => {
      expect(wrapper.text()).toContain('renter.accountSummary.arrears')
      expect(wrapper.text()).toContain('renter.accountSummary.penalties')
    })

    it('renders penaltiesCount with count param', () => {
      expect(wrapper.text()).toContain('renter.accountSummary.penaltiesCount')
    })
  })

  describe('current month partially paid', () => {
    let wrapper: ReturnType<typeof mountCard>

    beforeEach(() => {
      wrapper = mountCard(makeAccountSummary({
        current_month_due: 360000,
        current_month_paid: 180000,
        total_outstanding: 180000
      }))
    })

    it('shows current month due and paid keys', () => {
      expect(wrapper.text()).toContain('renter.accountSummary.due')
      expect(wrapper.text()).toContain('renter.accountSummary.paid')
    })
  })

  describe('accessibility', () => {
    it('has a dt/dd definition list structure for breakdown rows', () => {
      const wrapper = mountCard(makeAccountSummary({
        total_arrears: 360000,
        arrears_count: 1,
        oldest_arrears_date: '2025-01-01',
        total_outstanding: 360000
      }))
      expect(wrapper.find('dl').exists()).toBe(true)
      expect(wrapper.findAll('dt').length).toBeGreaterThan(0)
      expect(wrapper.findAll('dd').length).toBeGreaterThan(0)
    })
  })
})
