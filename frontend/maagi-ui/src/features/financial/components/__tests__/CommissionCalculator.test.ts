import { describe, it, expect, beforeEach, vi } from 'vitest'
import { mount, VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import CommissionCalculator from '../CommissionCalculator.vue'
import { useOwnerFinancialStore } from '@/stores/ownerFinancial'
import type { CommissionCalculationResponse } from '@/types/ownerFinancial'

// Mock the currency utility
vi.mock('@/utils/currency', () => ({
  formatMoney: vi.fn((amount) => `€${amount.amount.toFixed(2)}`)
}))

describe('CommissionCalculator', () => {
  let wrapper: VueWrapper
  let store: ReturnType<typeof useOwnerFinancialStore>
  
  const mockCalculationResponse: CommissionCalculationResponse = {
    commission: {
      type: 'PERCENTAGE',
      rate: 10,
      amount: { amount: 150, currency: 'EUR' },
      description: 'Standard management commission'
    },
    calculation: {
      baseAmount: { amount: 1500, currency: 'EUR' },
      baseRate: 10,
      calculatedAmount: { amount: 150, currency: 'EUR' },
      discounts: [],
      finalAmount: { amount: 150, currency: 'EUR' }
    },
    appliedRules: [
      'Standard percentage commission applied',
      'No minimum or maximum limits applied'
    ]
  }

  beforeEach(() => {
    const pinia = createPinia()
    setActivePinia(pinia)
    
    wrapper = mount(CommissionCalculator, {
      global: {
        plugins: [pinia]
      }
    })
    
    store = useOwnerFinancialStore()
    
    // Mock store method
    vi.spyOn(store, 'calculateCommission').mockResolvedValue(mockCalculationResponse)
  })

  it('renders the commission calculator correctly', () => {
    expect(wrapper.find('h3').text()).toBe('Commission Calculator')
    expect(wrapper.text()).toContain('Calculate management commissions for properties')
  })

  it('displays owner selection dropdown', () => {
    const ownerSelect = wrapper.find('#owner-select')
    expect(ownerSelect.exists()).toBe(true)
    expect(ownerSelect.attributes('required')).toBeDefined()
  })

  it('displays property selection dropdown', () => {
    const propertySelect = wrapper.find('#property-select')
    expect(propertySelect.exists()).toBe(true)
    expect(propertySelect.attributes('disabled')).toBeDefined() // Should be disabled when no owner selected
  })

  it('enables property selection when owner is selected', async () => {
    const ownerSelect = wrapper.find('#owner-select')
    await ownerSelect.setValue('1')
    
    await wrapper.vm.$nextTick()
    
    const propertySelect = wrapper.find('#property-select')
    expect(propertySelect.attributes('disabled')).toBeUndefined()
  })

  it('displays rent amount input', () => {
    const rentInput = wrapper.find('#rent-amount')
    expect(rentInput.exists()).toBe(true)
    expect(rentInput.attributes('type')).toBe('number')
    expect(rentInput.attributes('required')).toBeDefined()
  })

  it('displays commission type radio buttons', () => {
    const percentageRadio = wrapper.find('input[value="PERCENTAGE"]')
    const fixedRadio = wrapper.find('input[value="FIXED"]')
    
    expect(percentageRadio.exists()).toBe(true)
    expect(fixedRadio.exists()).toBe(true)
    expect(percentageRadio.attributes('checked')).toBeDefined() // Default should be percentage
  })

  it('updates commission rate input based on type selection', async () => {
    const fixedRadio = wrapper.find('input[value="FIXED"]')
    const rateInput = wrapper.find('#commission-rate')
    
    await fixedRadio.trigger('click')
    await wrapper.vm.$nextTick()
    
    expect(rateInput.attributes('step')).toBe('0.01')
    expect(wrapper.text()).toContain('Fixed Amount')
  })

  it('shows advanced options when toggled', async () => {
    const advancedToggle = wrapper.find('button:contains("Show Advanced")')
    expect(advancedToggle.exists()).toBe(true)
    
    await advancedToggle.trigger('click')
    await wrapper.vm.$nextTick()
    
    // Check if advanced fields are visible
    const firstMonthDiscount = wrapper.find('#first-month-discount')
    const loyaltyDiscount = wrapper.find('#loyalty-discount')
    
    expect(firstMonthDiscount.exists()).toBe(true)
    expect(loyaltyDiscount.exists()).toBe(true)
  })

  it('validates form before allowing calculation', async () => {
    const calculateBtn = wrapper.find('button[type="submit"]')
    expect(calculateBtn.attributes('disabled')).toBeDefined()
    
    // Fill required fields
    await wrapper.find('#owner-select').setValue('1')
    await wrapper.find('#property-select').setValue('1')
    await wrapper.find('#rent-amount').setValue('1500')
    await wrapper.find('#commission-rate').setValue('10')
    
    await wrapper.vm.$nextTick()
    
    expect(calculateBtn.attributes('disabled')).toBeUndefined()
  })

  it('submits calculation request correctly', async () => {
    // Fill form
    await wrapper.find('#owner-select').setValue('1')
    await wrapper.find('#property-select').setValue('1')
    await wrapper.find('#rent-amount').setValue('1500')
    await wrapper.find('#commission-rate').setValue('10')
    
    const form = wrapper.find('form')
    await form.trigger('submit.prevent')
    
    expect(store.calculateCommission).toHaveBeenCalledWith({
      ownerId: '1',
      propertyId: '1',
      rentAmount: { amount: 1500, currency: 'EUR' },
      commissionConfig: {
        type: 'PERCENTAGE',
        rate: 10
      }
    })
  })

  it('displays calculation results', async () => {
    // Set up form and trigger calculation
    await wrapper.find('#owner-select').setValue('1')
    await wrapper.find('#property-select').setValue('1')
    await wrapper.find('#rent-amount').setValue('1500')
    await wrapper.find('#commission-rate').setValue('10')
    
    const form = wrapper.find('form')
    await form.trigger('submit.prevent')
    
    await wrapper.vm.$nextTick()
    
    // Check if results are displayed
    expect(wrapper.text()).toContain('Calculation Results')
    expect(wrapper.text()).toContain('€150.00') // Final commission amount
    expect(wrapper.text()).toContain('Commission Summary')
  })

  it('displays applied rules in results', async () => {
    // Trigger calculation to show results
    await wrapper.find('#owner-select').setValue('1')
    await wrapper.find('#property-select').setValue('1')
    await wrapper.find('#rent-amount').setValue('1500')
    await wrapper.find('#commission-rate').setValue('10')
    
    const form = wrapper.find('form')
    await form.trigger('submit.prevent')
    
    await wrapper.vm.$nextTick()
    
    expect(wrapper.text()).toContain('Applied Rules')
    expect(wrapper.text()).toContain('Standard percentage commission applied')
  })

  it('handles minimum and maximum amounts', async () => {
    // Show advanced options
    const advancedToggle = wrapper.find('button:contains("Show Advanced")')
    await advancedToggle.trigger('click')
    
    // Set minimum and maximum amounts
    await wrapper.find('#min-amount').setValue('50')
    await wrapper.find('#max-amount').setValue('500')
    
    await wrapper.find('#owner-select').setValue('1')
    await wrapper.find('#property-select').setValue('1')
    await wrapper.find('#rent-amount').setValue('1500')
    await wrapper.find('#commission-rate').setValue('10')
    
    const form = wrapper.find('form')
    await form.trigger('submit.prevent')
    
    expect(store.calculateCommission).toHaveBeenCalledWith(
      expect.objectContaining({
        commissionConfig: expect.objectContaining({
          minimumAmount: { amount: 50, currency: 'EUR' },
          maximumAmount: { amount: 500, currency: 'EUR' }
        })
      })
    )
  })

  it('handles volume discount configuration', async () => {
    // Show advanced options
    const advancedToggle = wrapper.find('button:contains("Show Advanced")')
    await advancedToggle.trigger('click')
    
    // Set volume discount
    await wrapper.find('#volume-min').setValue('5000')
    await wrapper.find('#volume-discount').setValue('5')
    await wrapper.find('#volume-from').setValue('2025-01-01')
    
    await wrapper.find('#owner-select').setValue('1')
    await wrapper.find('#property-select').setValue('1')
    await wrapper.find('#rent-amount').setValue('1500')
    await wrapper.find('#commission-rate').setValue('10')
    
    const form = wrapper.find('form')
    await form.trigger('submit.prevent')
    
    expect(store.calculateCommission).toHaveBeenCalledWith(
      expect.objectContaining({
        commissionConfig: expect.objectContaining({
          volumeDiscount: {
            minimumMonthlyVolume: { amount: 5000, currency: 'EUR' },
            discountRate: 5,
            applicableFrom: '2025-01-01'
          }
        })
      })
    )
  })

  it('resets calculator correctly', async () => {
    // Fill form
    await wrapper.find('#owner-select').setValue('1')
    await wrapper.find('#property-select').setValue('1')
    await wrapper.find('#rent-amount').setValue('1500')
    
    const resetBtn = wrapper.find('button:contains("Reset")')
    await resetBtn.trigger('click')
    
    await wrapper.vm.$nextTick()
    
    // Check if form is reset
    expect(wrapper.find('#owner-select').element.value).toBe('')
    expect(wrapper.find('#property-select').element.value).toBe('')
    expect(wrapper.find('#rent-amount').element.value).toBe('')
  })

  it('handles calculation errors', async () => {
    // Mock error response
    vi.spyOn(store, 'calculateCommission').mockRejectedValue(new Error('Calculation failed'))
    
    await wrapper.find('#owner-select').setValue('1')
    await wrapper.find('#property-select').setValue('1')
    await wrapper.find('#rent-amount').setValue('1500')
    await wrapper.find('#commission-rate').setValue('10')
    
    const form = wrapper.find('form')
    await form.trigger('submit.prevent')
    
    await wrapper.vm.$nextTick()
    
    // Check if error is displayed
    expect(wrapper.text()).toContain('Calculation Error')
    expect(wrapper.text()).toContain('Calculation failed')
  })

  it('shows discount details when applicable', async () => {
    const mockResponseWithDiscounts: CommissionCalculationResponse = {
      ...mockCalculationResponse,
      calculation: {
        ...mockCalculationResponse.calculation,
        discounts: [
          {
            type: 'LOYALTY',
            description: 'Long-term client discount',
            discountRate: 5,
            discountAmount: { amount: 7.5, currency: 'EUR' }
          }
        ],
        finalAmount: { amount: 142.5, currency: 'EUR' }
      }
    }
    
    vi.spyOn(store, 'calculateCommission').mockResolvedValue(mockResponseWithDiscounts)
    
    await wrapper.find('#owner-select').setValue('1')
    await wrapper.find('#property-select').setValue('1')
    await wrapper.find('#rent-amount').setValue('1500')
    await wrapper.find('#commission-rate').setValue('10')
    
    const form = wrapper.find('form')
    await form.trigger('submit.prevent')
    
    await wrapper.vm.$nextTick()
    
    // Check if discount is displayed
    expect(wrapper.text()).toContain('Long-term client discount')
    expect(wrapper.text()).toContain('€7.50')
  })
})