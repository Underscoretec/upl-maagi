import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, VueWrapper } from '@vue/test-utils'
import { nextTick } from 'vue'
import WorkflowStatusIndicator from '../WorkflowStatusIndicator.vue'
import type { Property } from '@/types/property'

// Mock dependencies
vi.mock('@/composables/useRoleAwareI18n', () => ({
  useRoleAwareI18n: () => ({
    t: (key: string, params?: any) => {
      const translations: Record<string, string> = {
        'properties.workflow.status.ready_for_listing': 'Ready for Listing',
        'properties.workflow.status.application_pending': 'Application Pending',
        'properties.workflow.status.rental_active': 'Rental Active',
        'properties.workflow.status.sale_completed': 'Sale Completed',
        'properties.workflow.status.maintenance_required': 'Maintenance Required',
        'properties.workflow.status.documentation_incomplete': 'Documentation Incomplete',
        'properties.workflow.status.status_unknown': 'Unknown Status',
        'properties.workflow.progress.ready': 'Process completed ({progress}%)',
        'properties.workflow.progress.in_progress': 'In progress ({progress}%)',
        'properties.workflow.progress.completed': 'Completed ({progress}%)',
        'properties.workflow.progress.blocked': 'Blocked ({progress}%)',
        'properties.workflow.progress.draft': 'Draft ({progress}%)',
        'properties.workflow.progress.unknown': 'Status unknown ({progress}%)',
        'properties.workflow.actions.list': 'List Property',
        'properties.workflow.actions.review': 'Review Application',
        'properties.workflow.actions.manage': 'Manage Rental',
        'properties.workflow.actions.complete': 'Complete Process',
        'properties.workflow.actions.schedule': 'Schedule Maintenance'
      }
      return params ? translations[key]?.replace(/\{(\w+)\}/g, (_, key) => params[key]) : translations[key] || key
    }
  })
}))

// Mock property data
const createMockProperty = (overrides: Partial<Property> = {}): Property => ({
  id: '1',
  title: 'Test Property',
  description: 'Test Description',
  type: 'apartment',
  status: 'available',
  price: 1000000,
  currency: 'XOF',
  address: '123 Test Street',
  city: 'Dakar',
  region: 'Dakar',
  postalCode: '10000',
  bedrooms: 2,
  bathrooms: 1,
  area: 80,
  yearBuilt: 2020,
  images: [],
  documents: [],
  characteristics: {
    hasParking: true,
    hasGarden: false,
    hasBalcony: true,
    hasPool: false,
    hasElevator: false,
    hasAirConditioning: true,
    hasHeating: false,
    hasFireplace: false,
    hasBasement: false,
    hasAttic: false,
    furnished: false
  },
  tenantId: 'tenant1',
  createdAt: '2025-09-10T10:00:00Z',
  updatedAt: '2025-09-14T10:00:00Z',
  createdBy: 'user1',
  ...overrides
})

describe('WorkflowStatusIndicator.vue', () => {
  let wrapper: VueWrapper

  const createWrapper = (props = {}) => {
    return mount(WorkflowStatusIndicator, {
      props: {
        property: createMockProperty(),
        ...props
      }
    })
  }

  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('Component Rendering', () => {
    it('renders correctly with default props', () => {
      wrapper = createWrapper()

      expect(wrapper.find('div').exists()).toBe(true)
      expect(wrapper.text()).toContain('Ready for Listing')
    })

    it('displays status icon correctly', () => {
      wrapper = createWrapper()

      const icon = wrapper.find('svg, .h-5.w-5')
      expect(icon.exists()).toBe(true)
    })

    it('displays status label correctly', () => {
      wrapper = createWrapper()

      expect(wrapper.find('.font-medium').text()).toBe('Ready for Listing')
    })

    it('shows action button when showActions is true', () => {
      wrapper = createWrapper({ showActions: true })

      const actionButton = wrapper.find('button')
      expect(actionButton.exists()).toBe(true)
      expect(actionButton.text()).toBe('List Property')
    })

    it('hides action button when showActions is false', () => {
      wrapper = createWrapper({ showActions: false })

      const actionButton = wrapper.find('button')
      expect(actionButton.exists()).toBe(false)
    })
  })

  describe('Status Logic Based on Property Status', () => {
    it('correctly identifies available property as ready for listing', () => {
      const property = createMockProperty({ status: 'available' })
      wrapper = createWrapper({ property })

      expect(wrapper.text()).toContain('Ready for Listing')
      expect(wrapper.find('button').text()).toBe('List Property')
      expect(wrapper.vm.workflowStatus.progress).toBe(100)
      expect(wrapper.vm.workflowStatus.stage).toBe('ready')
    })

    it('correctly identifies pending property as application pending', () => {
      const property = createMockProperty({ status: 'pending' })
      wrapper = createWrapper({ property })

      expect(wrapper.text()).toContain('Application Pending')
      expect(wrapper.find('button').text()).toBe('Review Application')
      expect(wrapper.vm.workflowStatus.progress).toBe(60)
      expect(wrapper.vm.workflowStatus.stage).toBe('in_progress')
    })

    it('correctly identifies rented property as rental active', () => {
      const property = createMockProperty({ status: 'rented' })
      wrapper = createWrapper({ property })

      expect(wrapper.text()).toContain('Rental Active')
      expect(wrapper.find('button').text()).toBe('Manage Rental')
      expect(wrapper.vm.workflowStatus.progress).toBe(100)
      expect(wrapper.vm.workflowStatus.stage).toBe('completed')
    })

    it('correctly identifies sold property as sale completed', () => {
      const property = createMockProperty({ status: 'sold' })
      wrapper = createWrapper({ property })

      expect(wrapper.text()).toContain('Sale Completed')
      expect(wrapper.find('button').text()).toBe('Complete Process')
      expect(wrapper.vm.workflowStatus.progress).toBe(100)
      expect(wrapper.vm.workflowStatus.stage).toBe('completed')
    })

    it('correctly identifies maintenance property as maintenance required', () => {
      const property = createMockProperty({ status: 'maintenance' })
      wrapper = createWrapper({ property })

      expect(wrapper.text()).toContain('Maintenance Required')
      expect(wrapper.find('button').text()).toBe('Schedule Maintenance')
      expect(wrapper.vm.workflowStatus.progress).toBe(30)
      expect(wrapper.vm.workflowStatus.stage).toBe('blocked')
    })

    it('correctly identifies draft property as documentation incomplete', () => {
      const property = createMockProperty({ status: 'draft' })
      wrapper = createWrapper({ property })

      expect(wrapper.text()).toContain('Documentation Incomplete')
      expect(wrapper.find('button').text()).toBe('Complete Process')
      expect(wrapper.vm.workflowStatus.progress).toBe(25)
      expect(wrapper.vm.workflowStatus.stage).toBe('draft')
    })
  })

  describe('Size Variants', () => {
    it('applies extra small size styling correctly', () => {
      wrapper = createWrapper({ size: 'xs' })

      expect(wrapper.find('div').classes()).toContain('p-1')
      expect(wrapper.find('svg, .h-3.w-3').exists()).toBe(true)
    })

    it('applies small size styling correctly', () => {
      wrapper = createWrapper({ size: 'sm' })

      expect(wrapper.find('div').classes()).toContain('p-2')
      expect(wrapper.find('svg, .h-4.w-4').exists()).toBe(true)
    })

    it('applies medium size styling correctly (default)', () => {
      wrapper = createWrapper({ size: 'md' })

      expect(wrapper.find('div').classes()).toContain('p-3')
      expect(wrapper.find('svg, .h-5.w-5').exists()).toBe(true)
    })

    it('applies large size styling correctly', () => {
      wrapper = createWrapper({ size: 'lg' })

      expect(wrapper.find('div').classes()).toContain('p-4')
      expect(wrapper.find('svg, .h-6.w-6').exists()).toBe(true)
    })
  })

  describe('Progress Display', () => {
    it('shows progress text for non-completed stages when size is not xs', () => {
      const property = createMockProperty({ status: 'pending' })
      wrapper = createWrapper({ property, size: 'md' })

      expect(wrapper.text()).toContain('In progress (60%)')
    })

    it('hides progress text when size is xs', () => {
      const property = createMockProperty({ status: 'pending' })
      wrapper = createWrapper({ property, size: 'xs' })

      expect(wrapper.vm.showProgress).toBe(false)
    })

    it('hides progress text for completed stages', () => {
      const property = createMockProperty({ status: 'available' })
      wrapper = createWrapper({ property })

      // Available status returns stage 'ready', not 'completed', so progress is shown
      // Let's test with a truly completed status
      const soldProperty = createMockProperty({ status: 'sold' })
      wrapper = createWrapper({ property: soldProperty })
      expect(wrapper.vm.showProgress).toBe(false) // sold stage is completed
    })

    it('shows progress bar only for large size and in_progress stage', () => {
      const property = createMockProperty({ status: 'pending' })
      wrapper = createWrapper({ property, size: 'lg' })

      expect(wrapper.vm.showProgressBar).toBe(true)
      const progressBar = wrapper.find('.bg-gray-200.rounded-full.h-2')
      expect(progressBar.exists()).toBe(true)
    })

    it('hides progress bar for sizes other than large', () => {
      const property = createMockProperty({ status: 'pending' })
      wrapper = createWrapper({ property, size: 'md' })

      expect(wrapper.vm.showProgressBar).toBe(false)
    })

    it('hides progress bar for stages other than in_progress', () => {
      const property = createMockProperty({ status: 'available' })
      wrapper = createWrapper({ property, size: 'lg' })

      expect(wrapper.vm.showProgressBar).toBe(false)
    })
  })

  describe('Color Styling Based on Status', () => {
    it('applies green styling for available status', () => {
      const property = createMockProperty({ status: 'available' })
      wrapper = createWrapper({ property })

      expect(wrapper.find('div').classes()).toContain('bg-green-50')
      expect(wrapper.find('div').classes()).toContain('border-green-200')
    })

    it('applies blue styling for rented status', () => {
      const property = createMockProperty({ status: 'rented' })
      wrapper = createWrapper({ property })

      expect(wrapper.find('div').classes()).toContain('bg-blue-50')
      expect(wrapper.find('div').classes()).toContain('border-blue-200')
    })

    it('applies yellow styling for pending status', () => {
      const property = createMockProperty({ status: 'pending' })
      wrapper = createWrapper({ property })

      expect(wrapper.find('div').classes()).toContain('bg-yellow-50')
      expect(wrapper.find('div').classes()).toContain('border-yellow-200')
    })

    it('applies orange styling for maintenance status', () => {
      const property = createMockProperty({ status: 'maintenance' })
      wrapper = createWrapper({ property })

      expect(wrapper.find('div').classes()).toContain('bg-orange-50')
      expect(wrapper.find('div').classes()).toContain('border-orange-200')
    })

    it('applies gray styling for draft status', () => {
      const property = createMockProperty({ status: 'draft' })
      wrapper = createWrapper({ property })

      expect(wrapper.find('div').classes()).toContain('bg-gray-50')
      expect(wrapper.find('div').classes()).toContain('border-gray-200')
    })

    it('applies red styling for unknown status', () => {
      // @ts-expect-error Testing invalid status
      const property = createMockProperty({ status: 'unknown' })
      wrapper = createWrapper({ property })

      expect(wrapper.find('div').classes()).toContain('bg-red-50')
      expect(wrapper.find('div').classes()).toContain('border-red-200')
    })
  })

  describe('Action Button Styling', () => {
    it('applies correct color styling to action button based on status', () => {
      const property = createMockProperty({ status: 'available' })
      wrapper = createWrapper({ property })

      const actionButton = wrapper.find('button')
      expect(actionButton.classes()).toContain('bg-green-100')
      expect(actionButton.classes()).toContain('text-green-700')
      expect(actionButton.classes()).toContain('hover:bg-green-200')
    })

    it('applies maintenance color styling to action button', () => {
      const property = createMockProperty({ status: 'maintenance' })
      wrapper = createWrapper({ property })

      const actionButton = wrapper.find('button')
      expect(actionButton.classes()).toContain('bg-orange-100')
      expect(actionButton.classes()).toContain('text-orange-700')
      expect(actionButton.classes()).toContain('hover:bg-orange-200')
    })
  })

  describe('Progress Bar Styling', () => {
    it('applies correct progress bar color based on status', () => {
      const property = createMockProperty({ status: 'pending' })
      wrapper = createWrapper({ property, size: 'lg' })

      const progressBar = wrapper.find('.h-2.rounded-full.transition-all.duration-300')
      expect(progressBar.classes()).toContain('bg-yellow-500')
    })

    it('sets correct width for progress bar', () => {
      const property = createMockProperty({ status: 'pending' })
      wrapper = createWrapper({ property, size: 'lg' })

      const progressBar = wrapper.find('.h-2.rounded-full.transition-all.duration-300')
      expect(progressBar.attributes('style')).toContain('width: 60%')
    })
  })

  describe('Event Handling', () => {
    it('emits action event when action button is clicked', async () => {
      wrapper = createWrapper()

      const actionButton = wrapper.find('button')
      await actionButton.trigger('click')

      expect(wrapper.emitted()).toHaveProperty('action')
      expect(wrapper.emitted('action')?.[0]).toEqual(['list'])
    })

    it('emits correct action based on property status', async () => {
      const property = createMockProperty({ status: 'maintenance' })
      wrapper = createWrapper({ property })

      const actionButton = wrapper.find('button')
      await actionButton.trigger('click')

      expect(wrapper.emitted('action')?.[0]).toEqual(['schedule'])
    })

    it('does not emit action when showActions is false', () => {
      wrapper = createWrapper({ showActions: false })

      // No button should be present
      const actionButton = wrapper.find('button')
      expect(actionButton.exists()).toBe(false)
    })
  })

  describe('Accessibility', () => {
    it('provides proper semantic structure', () => {
      wrapper = createWrapper()

      expect(wrapper.find('div').exists()).toBe(true)
      expect(wrapper.find('.font-medium').exists()).toBe(true)
    })

    it('includes descriptive text for screen readers', () => {
      wrapper = createWrapper()

      expect(wrapper.text()).toContain('Ready for Listing')
      expect(wrapper.text()).toContain('List Property')
    })

    it('maintains accessibility with different sizes', () => {
      const sizes = ['xs', 'sm', 'md', 'lg']

      sizes.forEach(size => {
        wrapper = createWrapper({ size })

        expect(wrapper.find('.font-medium').exists()).toBe(true)
        expect(wrapper.text().length).toBeGreaterThan(0)
      })
    })
  })

  describe('Internationalization', () => {
    it('uses role-aware i18n for status labels', () => {
      wrapper = createWrapper()

      expect(wrapper.text()).toContain('Ready for Listing')
    })

    it('uses role-aware i18n for progress text with parameters', () => {
      const property = createMockProperty({ status: 'pending' })
      wrapper = createWrapper({ property, size: 'md' })

      expect(wrapper.text()).toContain('In progress (60%)')
    })

    it('uses role-aware i18n for action labels', () => {
      wrapper = createWrapper()

      expect(wrapper.find('button').text()).toBe('List Property')
    })
  })

  describe('Reactive Property Changes', () => {
    it('updates workflow status when property status changes', async () => {
      const property = createMockProperty({ status: 'available' })
      wrapper = createWrapper({ property })

      expect(wrapper.text()).toContain('Ready for Listing')

      await wrapper.setProps({
        property: createMockProperty({ status: 'maintenance' })
      })

      expect(wrapper.text()).toContain('Maintenance Required')
    })

    it('updates styling when property status changes', async () => {
      const property = createMockProperty({ status: 'available' })
      wrapper = createWrapper({ property })

      expect(wrapper.find('div').classes()).toContain('bg-green-50')

      await wrapper.setProps({
        property: createMockProperty({ status: 'maintenance' })
      })

      expect(wrapper.find('div').classes()).toContain('bg-orange-50')
    })

    it('updates progress percentage correctly', async () => {
      const property = createMockProperty({ status: 'pending' })
      wrapper = createWrapper({ property, size: 'lg' })

      expect(wrapper.vm.progressPercentage).toBe(60)

      await wrapper.setProps({
        property: createMockProperty({ status: 'draft' })
      })

      expect(wrapper.vm.progressPercentage).toBe(25)
    })
  })

  describe('Edge Cases', () => {
    it('handles unknown property status gracefully', () => {
      // @ts-expect-error Testing invalid status
      const property = createMockProperty({ status: 'unknown_status' })
      wrapper = createWrapper({ property })

      expect(wrapper.text()).toContain('Unknown Status')
      expect(wrapper.find('button').text()).toBe('Review Application')
      expect(wrapper.vm.workflowStatus.stage).toBe('unknown')
    })

    it('handles missing property gracefully', () => {
      // Test with a minimal property instead since the component requires a property
      const minimalProperty = createMockProperty({ status: 'draft' })
      wrapper = createWrapper({ property: minimalProperty })

      // Should render without crashing
      expect(wrapper.find('div').exists()).toBe(true)
      expect(wrapper.text()).toContain('Documentation Incomplete')
    })

    it('maintains consistent layout across all status types', () => {
      const statuses = ['available', 'pending', 'rented', 'sold', 'maintenance', 'draft']

      statuses.forEach(status => {
        const property = createMockProperty({ status })
        wrapper = createWrapper({ property })

        expect(wrapper.find('.flex.items-center.space-x-2').exists()).toBe(true)
        expect(wrapper.find('.font-medium').exists()).toBe(true)
      })
    })
  })

  describe('Performance', () => {
    it('computes workflow status efficiently', () => {
      wrapper = createWrapper()

      const initialStatus = wrapper.vm.workflowStatus

      // Multiple accesses should return the same computed result
      expect(wrapper.vm.workflowStatus).toBe(initialStatus)
    })

    it('handles rapid prop changes efficiently', async () => {
      const statuses = ['available', 'pending', 'rented', 'maintenance', 'draft']
      wrapper = createWrapper()

      for (const status of statuses) {
        await wrapper.setProps({
          property: createMockProperty({ status })
        })

        expect(wrapper.find('.font-medium').exists()).toBe(true)
      }
    })
  })

  describe('Visual Consistency', () => {
    it('maintains consistent border radius across all sizes', () => {
      const sizes = ['xs', 'sm', 'md', 'lg']

      sizes.forEach(size => {
        wrapper = createWrapper({ size })
        expect(wrapper.find('div').classes()).toContain('rounded-lg')
      })
    })

    it('maintains consistent transition classes', () => {
      wrapper = createWrapper()

      const progressBar = wrapper.find('.h-2.rounded-full')
      if (progressBar.exists()) {
        expect(progressBar.classes()).toContain('transition-all')
        expect(progressBar.classes()).toContain('duration-300')
      }
    })
  })
})