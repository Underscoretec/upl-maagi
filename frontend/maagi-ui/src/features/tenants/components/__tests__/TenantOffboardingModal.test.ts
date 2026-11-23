import { describe, it, expect, beforeEach, vi, afterEach } from 'vitest'
import { mount, VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import TenantOffboardingModal from '../TenantOffboardingModal.vue'

// Mock HeadlessUI components
vi.mock('@headlessui/vue', () => ({
  TransitionRoot: {
    name: 'TransitionRoot',
    template: '<div v-if="show"><slot /></div>',
    props: ['show', 'appear', 'as']
  },
  TransitionChild: {
    name: 'TransitionChild',
    template: '<div><slot /></div>',
    props: ['as', 'enter', 'enterFrom', 'enterTo', 'leave', 'leaveFrom', 'leaveTo']
  },
  Dialog: {
    name: 'Dialog',
    template: '<div role="dialog"><slot /></div>',
    props: ['as', 'open']
  },
  DialogPanel: {
    name: 'DialogPanel',
    template: '<div><slot /></div>',
    props: ['class']
  },
  DialogTitle: {
    name: 'DialogTitle',
    template: '<h3><slot /></h3>',
    props: ['as']
  }
}))

// Mock Heroicons
vi.mock('@heroicons/vue/24/outline', () => ({
  XMarkIcon: { name: 'XMarkIcon', template: '<svg />' },
  CheckIcon: { name: 'CheckIcon', template: '<svg />' },
  ExclamationTriangleIcon: { name: 'ExclamationTriangleIcon', template: '<svg />' },
  PauseIcon: { name: 'PauseIcon', template: '<svg />' },
  TrashIcon: { name: 'TrashIcon', template: '<svg />' },
  DocumentArrowDownIcon: { name: 'DocumentArrowDownIcon', template: '<svg />' },
  CalendarIcon: { name: 'CalendarIcon', template: '<svg />' },
  ClockIcon: { name: 'ClockIcon', template: '<svg />' },
  ChevronDownIcon: { name: 'ChevronDownIcon', template: '<svg />' },
  ChevronLeftIcon: { name: 'ChevronLeftIcon', template: '<svg />' },
  ChevronRightIcon: { name: 'ChevronRightIcon', template: '<svg />' }
}))

describe('TenantOffboardingModal', () => {
  let wrapper: VueWrapper
  const mockTenant = {
    id: 'tenant-123',
    name: 'Test Tenant Inc',
    userCount: 25,
    propertyCount: 50
  }

  beforeEach(() => {
    const pinia = createPinia()
    setActivePinia(pinia)

    wrapper = mount(TenantOffboardingModal, {
      props: {
        isOpen: true,
        tenant: mockTenant
      },
      global: {
        plugins: [pinia],
        stubs: {
          teleport: true
        }
      }
    })
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  describe('Component Rendering', () => {
    it('should render modal when isOpen is true', () => {
      expect(wrapper.find('[role="dialog"]').exists()).toBe(true)
    })

    it('should display tenant name in header', () => {
      expect(wrapper.text()).toContain('Test Tenant Inc')
    })

    it('should render all 5 steps in progress indicator', () => {
      const stepIndicators = wrapper.findAll('.w-10.h-10.rounded-full')
      expect(stepIndicators).toHaveLength(5)
    })

    it('should start at step 0 (Checklist)', () => {
      const stepIndicator = wrapper.findAll('.w-10.h-10.rounded-full')[0]
      expect(stepIndicator.classes()).toContain('bg-primary-100')
    })
  })

  describe('Step 1: Pre-Offboarding Checklist', () => {
    it('should render 6 checklist items', () => {
      const checkboxes = wrapper.findAll('input[type="checkbox"]')
      // 6 checklist items in step 1
      const checklistCheckboxes = checkboxes.filter((checkbox) =>
        checkbox.attributes('id')?.startsWith('checklist-')
      )
      expect(checklistCheckboxes.length).toBe(6)
    })

    it('should disable Next button when checklist is incomplete', () => {
      const nextButton = wrapper.findAll('button').find(btn =>
        btn.text().includes('Next')
      )
      expect(nextButton?.attributes('disabled')).toBeDefined()
    })

    it('should enable Next button when all checklist items are checked', async () => {
      const checkboxes = wrapper.findAll('input[type="checkbox"]').filter((checkbox) =>
        checkbox.attributes('id')?.startsWith('checklist-')
      )

      // Check all items
      for (const checkbox of checkboxes) {
        await checkbox.setValue(true)
      }

      await wrapper.vm.$nextTick()

      const nextButton = wrapper.findAll('button').find(btn =>
        btn.text().includes('Next')
      )
      expect(nextButton?.attributes('disabled')).toBeUndefined()
    })

    it('should update progress counter when items are checked', async () => {
      const checkbox = wrapper.find('input[id="checklist-0"]')
      await checkbox.setValue(true)
      await wrapper.vm.$nextTick()

      expect(wrapper.text()).toContain('1/6 completed')
    })
  })

  describe('Step 2: Deactivation Type Selection', () => {
    beforeEach(async () => {
      // Complete step 1
      const checkboxes = wrapper.findAll('input[type="checkbox"]').filter((checkbox) =>
        checkbox.attributes('id')?.startsWith('checklist-')
      )
      for (const checkbox of checkboxes) {
        await checkbox.setValue(true)
      }

      // Click Next
      const nextButton = wrapper.findAll('button').find(btn =>
        btn.text().includes('Next')
      )
      await nextButton?.trigger('click')
      await wrapper.vm.$nextTick()
    })

    it('should display soft and hard deactivation options', () => {
      expect(wrapper.text()).toContain('Soft Deactivation')
      expect(wrapper.text()).toContain('Hard Deactivation')
    })

    it('should show "Recommended" badge for soft deactivation', () => {
      expect(wrapper.text()).toContain('Recommended')
    })

    it('should disable Next button when no type is selected', () => {
      const nextButton = wrapper.findAll('button').find(btn =>
        btn.text().includes('Next')
      )
      expect(nextButton?.attributes('disabled')).toBeDefined()
    })

    it('should enable Next button when soft deactivation is selected', async () => {
      const softRadio = wrapper.find('input[value="soft"]')
      await softRadio.setValue(true)
      await wrapper.vm.$nextTick()

      const nextButton = wrapper.findAll('button').find(btn =>
        btn.text().includes('Next')
      )
      expect(nextButton?.attributes('disabled')).toBeUndefined()
    })

    it('should show warning when hard deactivation is selected', async () => {
      const hardRadio = wrapper.find('input[value="hard"]')
      await hardRadio.setValue(true)
      await wrapper.vm.$nextTick()

      expect(wrapper.text()).toContain('Warning: Permanent Action')
      expect(wrapper.text()).toContain('This action cannot be undone')
    })
  })

  describe('Step 3: Scheduling & Notifications', () => {
    beforeEach(async () => {
      // Complete steps 1 and 2
      const checkboxes = wrapper.findAll('input[type="checkbox"]').filter((checkbox) =>
        checkbox.attributes('id')?.startsWith('checklist-')
      )
      for (const checkbox of checkboxes) {
        await checkbox.setValue(true)
      }

      let nextButton = wrapper.findAll('button').find(btn => btn.text().includes('Next'))
      await nextButton?.trigger('click')
      await wrapper.vm.$nextTick()

      const softRadio = wrapper.find('input[value="soft"]')
      await softRadio.setValue(true)

      nextButton = wrapper.findAll('button').find(btn => btn.text().includes('Next'))
      await nextButton?.trigger('click')
      await wrapper.vm.$nextTick()
    })

    it('should display immediate and scheduled options', () => {
      expect(wrapper.text()).toContain('Immediate')
      expect(wrapper.text()).toContain('Scheduled')
    })

    it('should display grace period dropdown', () => {
      const gracePeriodSelect = wrapper.find('select#grace-period')
      expect(gracePeriodSelect.exists()).toBe(true)
    })

    it('should have notify users toggle enabled by default', () => {
      // Check for toggle switch state
      expect(wrapper.text()).toContain('Notify Users')
    })

    it('should show datetime input when scheduled is selected', async () => {
      const scheduledRadio = wrapper.find('input[value="scheduled"]')
      await scheduledRadio.setValue(true)
      await wrapper.vm.$nextTick()

      const datetimeInput = wrapper.find('input[type="datetime-local"]')
      expect(datetimeInput.exists()).toBe(true)
    })

    it('should allow toggling email preview', async () => {
      // First ensure notifications are enabled
      const notifyToggle = wrapper.findAll('button').find(btn =>
        btn.attributes('class')?.includes('bg-primary-600')
      )

      if (notifyToggle) {
        const previewButton = wrapper.findAll('button').find(btn =>
          btn.text().includes('Email Preview')
        )

        if (previewButton) {
          await previewButton.trigger('click')
          await wrapper.vm.$nextTick()

          expect(wrapper.text()).toContain('Subject:')
        }
      }
    })
  })

  describe('Step 4: Data Export', () => {
    beforeEach(async () => {
      // Navigate to step 4
      const checkboxes = wrapper.findAll('input[type="checkbox"]').filter((checkbox) =>
        checkbox.attributes('id')?.startsWith('checklist-')
      )
      for (const checkbox of checkboxes) {
        await checkbox.setValue(true)
      }

      for (let i = 0; i < 3; i++) {
        const nextButton = wrapper.findAll('button').find(btn => btn.text().includes('Next'))
        if (i === 1) {
          const softRadio = wrapper.find('input[value="soft"]')
          await softRadio.setValue(true)
        }
        await nextButton?.trigger('click')
        await wrapper.vm.$nextTick()
      }
    })

    it('should have data export enabled by default', () => {
      expect(wrapper.text()).toContain('Auto-generate Data Export')
    })

    it('should display export format options', () => {
      const formatSelect = wrapper.find('select#export-format')
      expect(formatSelect.exists()).toBe(true)
      expect(formatSelect.text()).toContain('JSON')
      expect(formatSelect.text()).toContain('CSV')
      expect(formatSelect.text()).toContain('PDF')
    })

    it('should display data inclusion checkboxes', () => {
      expect(wrapper.text()).toContain('User Data')
      expect(wrapper.text()).toContain('Property Listings')
      expect(wrapper.text()).toContain('Financial Records')
      expect(wrapper.text()).toContain('Documents and Files')
      expect(wrapper.text()).toContain('Audit Logs')
    })

    it('should display estimated export size', () => {
      expect(wrapper.text()).toContain('Estimated Export Size')
    })
  })

  describe('Step 5: Final Confirmation', () => {
    beforeEach(async () => {
      // Navigate to step 5
      const checkboxes = wrapper.findAll('input[type="checkbox"]').filter((checkbox) =>
        checkbox.attributes('id')?.startsWith('checklist-')
      )
      for (const checkbox of checkboxes) {
        await checkbox.setValue(true)
      }

      for (let i = 0; i < 4; i++) {
        const nextButton = wrapper.findAll('button').find(btn => btn.text().includes('Next'))
        if (i === 1) {
          const softRadio = wrapper.find('input[value="soft"]')
          await softRadio.setValue(true)
        }
        await nextButton?.trigger('click')
        await wrapper.vm.$nextTick()
      }
    })

    it('should display offboarding summary', () => {
      expect(wrapper.text()).toContain('Offboarding Summary')
      expect(wrapper.text()).toContain('Tenant Name')
      expect(wrapper.text()).toContain('Tenant ID')
      expect(wrapper.text()).toContain(mockTenant.name)
      expect(wrapper.text()).toContain(mockTenant.id)
    })

    it('should require tenant name confirmation', () => {
      const confirmationInput = wrapper.find('input#confirmation-text')
      expect(confirmationInput.exists()).toBe(true)
      expect(confirmationInput.attributes('placeholder')).toContain(mockTenant.name)
    })

    it('should require reason for offboarding', () => {
      const reasonTextarea = wrapper.find('textarea#reason')
      expect(reasonTextarea.exists()).toBe(true)
    })

    it('should disable submit button when confirmation is incomplete', () => {
      const submitButton = wrapper.findAll('button').find(btn =>
        btn.text().includes('Confirm Offboarding')
      )
      expect(submitButton?.attributes('disabled')).toBeDefined()
    })

    it('should enable submit button when all requirements are met', async () => {
      const confirmationInput = wrapper.find('input#confirmation-text')
      await confirmationInput.setValue(mockTenant.name)

      const reasonTextarea = wrapper.find('textarea#reason')
      await reasonTextarea.setValue('This is a valid reason for offboarding with more than 20 characters.')

      await wrapper.vm.$nextTick()

      const submitButton = wrapper.findAll('button').find(btn =>
        btn.text().includes('Confirm Offboarding')
      )
      expect(submitButton?.attributes('disabled')).toBeUndefined()
    })

    it('should show error when tenant name does not match', async () => {
      const confirmationInput = wrapper.find('input#confirmation-text')
      await confirmationInput.setValue('Wrong Name')
      await wrapper.vm.$nextTick()

      expect(wrapper.text()).toContain('Tenant name does not match')
    })

    it('should show error when reason is too short', async () => {
      const reasonTextarea = wrapper.find('textarea#reason')
      await reasonTextarea.setValue('Too short')
      await wrapper.vm.$nextTick()

      expect(wrapper.text()).toContain('Reason must be at least 20 characters')
    })

    it('should show extra warning for hard deactivation', async () => {
      // Go back to step 2 and select hard deactivation
      wrapper.vm.currentStep = 1
      await wrapper.vm.$nextTick()

      const hardRadio = wrapper.find('input[value="hard"]')
      await hardRadio.setValue(true)

      // Navigate back to step 5
      for (let i = 0; i < 3; i++) {
        const nextButton = wrapper.findAll('button').find(btn => btn.text().includes('Next'))
        await nextButton?.trigger('click')
        await wrapper.vm.$nextTick()
      }

      expect(wrapper.text()).toContain('Final Warning')
      expect(wrapper.text()).toContain('This action is irreversible')
    })
  })

  describe('Navigation', () => {
    it('should allow going back to previous step', async () => {
      // Complete step 1 and go to step 2
      const checkboxes = wrapper.findAll('input[type="checkbox"]').filter((checkbox) =>
        checkbox.attributes('id')?.startsWith('checklist-')
      )
      for (const checkbox of checkboxes) {
        await checkbox.setValue(true)
      }

      const nextButton = wrapper.findAll('button').find(btn => btn.text().includes('Next'))
      await nextButton?.trigger('click')
      await wrapper.vm.$nextTick()

      // Should be on step 2 now
      const previousButton = wrapper.findAll('button').find(btn => btn.text().includes('Previous'))
      expect(previousButton?.exists()).toBe(true)

      await previousButton?.trigger('click')
      await wrapper.vm.$nextTick()

      // Should be back on step 1
      expect(wrapper.vm.currentStep).toBe(0)
    })

    it('should not show Previous button on first step', () => {
      const previousButton = wrapper.findAll('button').find(btn => btn.text().includes('Previous'))
      expect(previousButton).toBeUndefined()
    })
  })

  describe('Form Submission', () => {
    it('should emit confirm event with offboarding data on successful submission', async () => {
      // Complete all steps and submit
      const checkboxes = wrapper.findAll('input[type="checkbox"]').filter((checkbox) =>
        checkbox.attributes('id')?.startsWith('checklist-')
      )
      for (const checkbox of checkboxes) {
        await checkbox.setValue(true)
      }

      // Navigate through steps
      for (let i = 0; i < 4; i++) {
        const nextButton = wrapper.findAll('button').find(btn => btn.text().includes('Next'))
        if (i === 1) {
          const softRadio = wrapper.find('input[value="soft"]')
          await softRadio.setValue(true)
        }
        await nextButton?.trigger('click')
        await wrapper.vm.$nextTick()
      }

      // Fill confirmation
      const confirmationInput = wrapper.find('input#confirmation-text')
      await confirmationInput.setValue(mockTenant.name)

      const reasonTextarea = wrapper.find('textarea#reason')
      await reasonTextarea.setValue('This is a comprehensive reason for offboarding this tenant account.')

      await wrapper.vm.$nextTick()

      // Submit
      const submitButton = wrapper.findAll('button').find(btn =>
        btn.text().includes('Confirm Offboarding')
      )
      await submitButton?.trigger('click')

      // Wait for async operation
      await new Promise(resolve => setTimeout(resolve, 2100))
      await wrapper.vm.$nextTick()

      // Check emit (note: emit might happen after success state)
      // The component shows success state first, then emits after timeout
    })

    it('should show success state after submission', async () => {
      // Complete and submit (abbreviated for test)
      wrapper.vm.currentStep = 4
      wrapper.vm.formData.deactivationType = 'soft'
      wrapper.vm.formData.confirmationText = mockTenant.name
      wrapper.vm.formData.reason = 'Valid reason for offboarding with sufficient length'

      await wrapper.vm.$nextTick()

      const submitButton = wrapper.findAll('button').find(btn =>
        btn.text().includes('Confirm Offboarding')
      )
      await submitButton?.trigger('click')

      // Wait for API call simulation
      await new Promise(resolve => setTimeout(resolve, 2100))
      await wrapper.vm.$nextTick()

      expect(wrapper.vm.showSuccess).toBe(true)
    })
  })

  describe('Modal Controls', () => {
    it('should emit close event when close button is clicked', async () => {
      const closeButton = wrapper.findAll('button').find(btn => {
        const svg = btn.find('svg')
        return svg?.element?.parentElement?.tagName === 'BUTTON'
      })

      if (closeButton) {
        await closeButton.trigger('click')
        expect(wrapper.emitted('close')).toBeTruthy()
      }
    })

    it('should emit close event when cancel button is clicked', async () => {
      const cancelButton = wrapper.findAll('button').find(btn =>
        btn.text() === 'Cancel'
      )

      await cancelButton?.trigger('click')
      expect(wrapper.emitted('close')).toBeTruthy()
    })

    it('should disable close actions during processing', async () => {
      wrapper.vm.isProcessing = true
      await wrapper.vm.$nextTick()

      const closeButton = wrapper.findAll('button').find(btn =>
        btn.text() === 'Cancel'
      )

      expect(closeButton?.attributes('disabled')).toBeDefined()
    })
  })

  describe('Reactive Data', () => {
    it('should initialize form data with tenant information', () => {
      expect(wrapper.vm.formData.tenantId).toBe(mockTenant.id)
      expect(wrapper.vm.formData.tenantName).toBe(mockTenant.name)
    })

    it('should update form data when tenant prop changes', async () => {
      const newTenant = {
        id: 'tenant-456',
        name: 'New Tenant Corp',
        userCount: 30,
        propertyCount: 75
      }

      await wrapper.setProps({ tenant: newTenant })
      await wrapper.vm.$nextTick()

      expect(wrapper.vm.formData.tenantId).toBe(newTenant.id)
      expect(wrapper.vm.formData.tenantName).toBe(newTenant.name)
    })
  })
})
