import { describe, it, expect, beforeEach, vi, afterEach } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import RenterPaymentView from '../RenterPaymentView.vue'
import * as paymentApi from '@/services/paymentApi'
import * as leaseApi from '@/services/leaseApi'

// Mock the unified role system composables
vi.mock('@/composables/useOptimizedRoleSystem', () => ({
  useOptimizedRoleSystem: () => ({
    currentProfile: { value: 'RENTER_PORTAL' },
    hasPermission: () => true,
    isLoading: { value: false }
  })
}))

vi.mock('@/composables/useRoleAwareI18n', () => ({
  useRoleAwareI18n: () => ({
    t: (key: string) => key,
    currentLocale: { value: 'en' }
  })
}))

vi.mock('@/composables/useUserContext', () => ({
  useUserContext: () => ({
    userFullName: { value: 'John Doe' },
    userInitials: { value: 'JD' },
    isAuthenticated: { value: true }
  })
}))

// Mock SmartRoleWrapper component
vi.mock('@/components/adaptive/SmartRoleWrapper.vue', () => ({
  default: {
    name: 'SmartRoleWrapper',
    template: '<div data-testid="smart-role-wrapper"><slot /></div>'
  }
}))

// Mock API services
vi.mock('@/services/paymentApi', () => ({
  paymentApi: {
    getPaymentInfo: vi.fn(),
    getPaymentHistory: vi.fn(),
    submitPayment: vi.fn()
  }
}))

vi.mock('@/services/leaseApi', () => ({
  leaseApi: {
    getLeases: vi.fn()
  }
}))

// Mock router
const mockPush = vi.fn()
vi.mock('vue-router', () => ({
  useRouter: () => ({
    push: mockPush
  })
}))

describe('RenterPaymentView', () => {
  let wrapper: any
  let pinia: any

  beforeEach(() => {
    // Setup Pinia
    pinia = createPinia()
    setActivePinia(pinia)

    // Reset all mocks
    vi.clearAllMocks()

    // Mock successful lease API response
    vi.mocked(leaseApi.leaseApi.getLeases).mockResolvedValue({
      leases: [{ propertyId: 'prop-123' }]
    })

    // Mock payment info response
    vi.mocked(paymentApi.paymentApi.getPaymentInfo).mockResolvedValue({
      currentRent: 1200,
      balanceDue: 150,
      totalDue: 1350,
      dueDate: '2025-01-01'
    })

    // Mock payment history response
    vi.mocked(paymentApi.paymentApi.getPaymentHistory).mockResolvedValue({
      payments: [
        {
          id: '1',
          date: '2024-12-01',
          amount: 1200,
          method: 'credit_card',
          status: 'completed'
        }
      ]
    })

    // Mount component with minimal setup
    wrapper = mount(RenterPaymentView, {
      global: {
        plugins: [pinia],
        stubs: {
          'SmartRoleWrapper': true,
          'RouterLink': true
        },
        mocks: {
          $t: (key: string) => key,
          $route: { name: 'renter-payment' },
          $router: { push: mockPush }
        }
      }
    })
  })

  afterEach(() => {
    wrapper?.unmount()
  })

  describe('Component Rendering', () => {
    it('renders the component correctly', () => {
      expect(wrapper.exists()).toBe(true)
    })

    it('shows legacy payment view when unified roles are disabled', () => {
      const legacyForm = wrapper.find('.legacy-renter-payment')
      expect(legacyForm.exists()).toBe(true)
    })

    it('displays the correct title', () => {
      const title = wrapper.find('h1')
      expect(title.text()).toBe('payment.title')
    })

    it('displays loading state initially', () => {
      expect(wrapper.text()).toContain('Loading payment information...')
    })

    it('preserves SmartRoleWrapper integration structure for future use', () => {
      const componentContent = wrapper.html()
      expect(componentContent).toContain('SmartRoleWrapper')
    })
  })

  describe('Payment Information Display', () => {
    beforeEach(async () => {
      await wrapper.vm.$nextTick()
      // Wait for async loading to complete
      await new Promise(resolve => setTimeout(resolve, 0))
    })

    it('displays current balance information', () => {
      expect(wrapper.text()).toContain('payment.currentBalance')
      expect(wrapper.text()).toContain('1200.00')
      expect(wrapper.text()).toContain('150.00')
      expect(wrapper.text()).toContain('1350.00')
    })

    it('shows payment form', () => {
      const form = wrapper.find('form')
      expect(form.exists()).toBe(true)
    })

    it('displays payment amount input', () => {
      const amountInput = wrapper.find('input[type="number"]')
      expect(amountInput.exists()).toBe(true)
      expect(amountInput.attributes('step')).toBe('0.01')
      expect(amountInput.attributes('min')).toBe('0')
    })

    it('displays payment method selector', () => {
      const methodSelect = wrapper.find('select')
      expect(methodSelect.exists()).toBe(true)
      expect(methodSelect.html()).toContain('payment.methods.creditCard')
      expect(methodSelect.html()).toContain('payment.methods.bankTransfer')
    })

    it('displays payment date input', () => {
      const dateInput = wrapper.find('input[type="date"]')
      expect(dateInput.exists()).toBe(true)
    })

    it('displays notes textarea', () => {
      const notesTextarea = wrapper.find('textarea')
      expect(notesTextarea.exists()).toBe(true)
    })

    it('displays auto-pay checkbox', () => {
      const autoPayCheckbox = wrapper.find('input[type="checkbox"]')
      expect(autoPayCheckbox.exists()).toBe(true)
    })
  })

  describe('Quick Amount Buttons', () => {
    beforeEach(async () => {
      await wrapper.vm.$nextTick()
      await new Promise(resolve => setTimeout(resolve, 0))
    })

    it('displays quick amount buttons', () => {
      const buttons = wrapper.findAll('button[type="button"]')
      expect(buttons.length).toBeGreaterThan(0)
    })

    it('sets monthly rent amount when clicked', async () => {
      const monthlyRentButton = wrapper.findAll('button[type="button"]').find((button: any) =>
        button.text().includes('1200.00')
      )
      expect(monthlyRentButton).toBeTruthy()

      if (monthlyRentButton) {
        await monthlyRentButton.trigger('click')
        const amountInput = wrapper.find('input[type="number"]')
        expect(amountInput.element.value).toBe('1200')
      }
    })

    it('sets full balance amount when clicked', async () => {
      const fullBalanceButton = wrapper.findAll('button[type="button"]').find((button: any) =>
        button.text().includes('1350.00')
      )
      expect(fullBalanceButton).toBeTruthy()

      if (fullBalanceButton) {
        await fullBalanceButton.trigger('click')
        const amountInput = wrapper.find('input[type="number"]')
        expect(amountInput.element.value).toBe('1350')
      }
    })
  })

  describe('Recent Payments Table', () => {
    beforeEach(async () => {
      await wrapper.vm.$nextTick()
      await new Promise(resolve => setTimeout(resolve, 0))
    })

    it('displays recent payments table', () => {
      const table = wrapper.find('table')
      expect(table.exists()).toBe(true)
    })

    it('shows payment history headers', () => {
      expect(wrapper.text()).toContain('payment.table.date')
      expect(wrapper.text()).toContain('payment.table.amount')
      expect(wrapper.text()).toContain('payment.table.method')
      expect(wrapper.text()).toContain('payment.table.status')
    })

    it('displays payment history data', () => {
      const tableRows = wrapper.findAll('tbody tr')
      expect(tableRows.length).toBe(1)
      expect(wrapper.text()).toContain('1200.00')
      expect(wrapper.text()).toContain('payment.methods.credit_card')
      expect(wrapper.text()).toContain('payment.status.completed')
    })
  })

  describe('Form Interaction', () => {
    beforeEach(async () => {
      await wrapper.vm.$nextTick()
      await new Promise(resolve => setTimeout(resolve, 0))
    })

    it('updates form values when user inputs data', async () => {
      const amountInput = wrapper.find('input[type="number"]')
      await amountInput.setValue('500')

      const methodSelect = wrapper.find('select')
      await methodSelect.setValue('credit_card')

      const notesTextarea = wrapper.find('textarea')
      await notesTextarea.setValue('Partial payment')

      expect(amountInput.element.value).toBe('500')
      expect(methodSelect.element.value).toBe('credit_card')
      expect(notesTextarea.element.value).toBe('Partial payment')
    })

    it('shows submit and cancel buttons', () => {
      const submitButton = wrapper.find('button[type="submit"]')
      expect(submitButton.exists()).toBe(true)
      expect(submitButton.text()).toBe('payment.submitPayment')

      const cancelLink = wrapper.find('a')
      expect(cancelLink.exists()).toBe(true)
      expect(cancelLink.text()).toBe('common.cancel')
    })

    it('navigates to renter dashboard on cancel', () => {
      const cancelLink = wrapper.find('a')
      expect(cancelLink.attributes('href')).toBe('/renter/dashboard')
    })
  })

  describe('Form Submission', () => {
    beforeEach(async () => {
      vi.mocked(paymentApi.paymentApi.submitPayment).mockResolvedValue({})
      await wrapper.vm.$nextTick()
      await new Promise(resolve => setTimeout(resolve, 0))
    })

    it('submits payment with correct data', async () => {
      // Fill out form
      await wrapper.find('input[type="number"]').setValue('1200')
      await wrapper.find('select').setValue('credit_card')
      await wrapper.find('textarea').setValue('Monthly rent payment')

      // Submit form
      await wrapper.find('form').trigger('submit.prevent')

      expect(paymentApi.paymentApi.submitPayment).toHaveBeenCalledWith(
        expect.objectContaining({
          propertyId: 'prop-123',
          amount: 1200,
          paymentMethod: 'credit_card',
          notes: 'Monthly rent payment'
        })
      )
    })

    it('shows success message after successful submission', async () => {
      // Fill required fields
      await wrapper.find('input[type="number"]').setValue('1200')
      await wrapper.find('select').setValue('credit_card')

      // Submit form
      await wrapper.find('form').trigger('submit.prevent')
      await wrapper.vm.$nextTick()

      expect(wrapper.text()).toContain('Payment of $1200.00 has been submitted successfully!')
    })

    it('shows error message when submission fails', async () => {
      vi.mocked(paymentApi.paymentApi.submitPayment).mockRejectedValue(
        new Error('Payment failed')
      )

      // Fill required fields
      await wrapper.find('input[type="number"]').setValue('1200')
      await wrapper.find('select').setValue('credit_card')

      // Submit form
      await wrapper.find('form').trigger('submit.prevent')
      await wrapper.vm.$nextTick()

      expect(wrapper.text()).toContain('Payment submission failed')
    })

    it('validates required fields before submission', async () => {
      // Try to submit empty form
      await wrapper.find('form').trigger('submit.prevent')

      // Form should not submit without required fields
      expect(paymentApi.paymentApi.submitPayment).not.toHaveBeenCalled()
    })

    it('validates payment amount does not exceed total due', async () => {
      // Try to submit with amount exceeding total due
      await wrapper.find('input[type="number"]').setValue('2000')
      await wrapper.find('select').setValue('credit_card')
      await wrapper.find('form').trigger('submit.prevent')

      // Should show error message
      expect(wrapper.text()).toContain('Payment amount cannot exceed')
      expect(paymentApi.paymentApi.submitPayment).not.toHaveBeenCalled()
    })

    it('shows loading state during submission', async () => {
      const submitButton = wrapper.find('button[type="submit"]')
      
      // Fill required fields
      await wrapper.find('input[type="number"]').setValue('1200')
      await wrapper.find('select').setValue('credit_card')

      // Create a promise that doesn't resolve immediately
      let resolvePayment: any
      vi.mocked(paymentApi.paymentApi.submitPayment).mockImplementation(() => {
        return new Promise(resolve => {
          resolvePayment = resolve
        })
      })

      // Submit form
      await wrapper.find('form').trigger('submit.prevent')
      await wrapper.vm.$nextTick()

      expect(submitButton.text()).toBe('payment.processing')
      expect(submitButton.attributes('disabled')).toBeDefined()

      // Resolve the promise
      resolvePayment({})
      await wrapper.vm.$nextTick()
      await new Promise(resolve => setTimeout(resolve, 0))

      expect(submitButton.text()).toBe('payment.submitPayment')
    })
  })

  describe('Error Handling', () => {
    it('shows error when no active lease found', async () => {
      // Mock no active leases
      vi.mocked(leaseApi.leaseApi.getLeases).mockResolvedValue({ leases: [] })

      const wrapper = mount(RenterPaymentView, {
        global: {
          plugins: [pinia],
          stubs: {
            'SmartRoleWrapper': true,
            'RouterLink': true
          },
          mocks: {
            $t: (key: string) => key,
            $route: { name: 'renter-payment' },
            $router: { push: mockPush }
          }
        }
      })

      await wrapper.vm.$nextTick()
      await new Promise(resolve => setTimeout(resolve, 0))

      expect(wrapper.text()).toContain('No active lease found')
    })

    it('shows error when payment info loading fails', async () => {
      vi.mocked(paymentApi.paymentApi.getPaymentInfo).mockRejectedValue(
        new Error('Failed to load payment info')
      )

      const wrapper = mount(RenterPaymentView, {
        global: {
          plugins: [pinia],
          stubs: {
            'SmartRoleWrapper': true,
            'RouterLink': true
          },
          mocks: {
            $t: (key: string) => key,
            $route: { name: 'renter-payment' },
            $router: { push: mockPush }
          }
        }
      })

      await wrapper.vm.$nextTick()
      await new Promise(resolve => setTimeout(resolve, 0))

      expect(wrapper.text()).toContain('Unable to load payment information')
    })
  })

  describe('Date Handling', () => {
    beforeEach(async () => {
      await wrapper.vm.$nextTick()
      await new Promise(resolve => setTimeout(resolve, 0))
    })

    it('sets payment date to today by default', () => {
      const dateInput = wrapper.find('input[type="date"]')
      const today = new Date().toISOString().split('T')[0]
      expect(dateInput.element.value).toBe(today)
    })

    it('has correct min and max date constraints', () => {
      const dateInput = wrapper.find('input[type="date"]')
      const today = new Date().toISOString().split('T')[0]
      
      expect(dateInput.attributes('min')).toBe(today)
      expect(dateInput.attributes('max')).toBeDefined()
    })
  })

  describe('Auto-pay Feature', () => {
    beforeEach(async () => {
      await wrapper.vm.$nextTick()
      await new Promise(resolve => setTimeout(resolve, 0))
    })

    it('includes auto-pay option in form submission', async () => {
      vi.mocked(paymentApi.paymentApi.submitPayment).mockResolvedValue({})

      // Fill required fields and enable auto-pay
      await wrapper.find('input[type="number"]').setValue('1200')
      await wrapper.find('select').setValue('credit_card')
      await wrapper.find('input[type="checkbox"]').setValue(true)

      // Submit form
      await wrapper.find('form').trigger('submit.prevent')

      expect(paymentApi.paymentApi.submitPayment).toHaveBeenCalledWith(
        expect.objectContaining({
          enableAutoPay: true
        })
      )
    })
  })

  describe('Component Props and Data', () => {
    it('does not require any props', () => {
      expect(Object.keys(wrapper.props())).toHaveLength(0)
    })

    it('has the correct component structure', () => {
      expect(wrapper.find('.legacy-renter-payment').exists()).toBe(true)
    })
  })

  describe('Accessibility', () => {
    beforeEach(async () => {
      await wrapper.vm.$nextTick()
      await new Promise(resolve => setTimeout(resolve, 0))
    })

    it('has proper form structure with labels', () => {
      const labels = wrapper.findAll('label')
      expect(labels.length).toBeGreaterThan(0)
    })

    it('has required field indicators', () => {
      expect(wrapper.html()).toContain('text-red-500')
    })

    it('uses semantic form elements', () => {
      expect(wrapper.find('form').exists()).toBe(true)
      expect(wrapper.find('input[type="number"]').exists()).toBe(true)
      expect(wrapper.find('select').exists()).toBe(true)
      expect(wrapper.find('textarea').exists()).toBe(true)
    })

    it('has proper table structure for accessibility', () => {
      const table = wrapper.find('table')
      expect(table.exists()).toBe(true)
      expect(wrapper.find('thead').exists()).toBe(true)
      expect(wrapper.find('tbody').exists()).toBe(true)
    })
  })

  describe('Amount Formatting', () => {
    beforeEach(async () => {
      await wrapper.vm.$nextTick()
      await new Promise(resolve => setTimeout(resolve, 0))
    })

    it('formats currency amounts correctly', () => {
      expect(wrapper.text()).toContain('1200.00')
      expect(wrapper.text()).toContain('150.00')
      expect(wrapper.text()).toContain('1350.00')
    })
  })
})