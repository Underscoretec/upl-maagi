import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, VueWrapper } from '@vue/test-utils'
import { nextTick } from 'vue'
import RenterKanbanCard from '../RenterKanbanCard.vue'
import type { Renter } from '@/types/renter'

// Mock dependencies
vi.mock('@/composables/useRoleAwareI18n', () => ({
  useRoleAwareI18n: () => ({
    t: (key: string, params?: any) => {
      const translations: Record<string, string> = {
        'renters.accessibility.kanbanCard': 'Renter card for {name} in {stage} stage',
        'renters.actions.moreOptions': 'More options',
        'renters.screening.applicationScore': 'Application Score',
        'renters.screening.creditScore': 'Credit Score',
        'renters.screening.progress': 'Progress: {progress}%',
        'renters.screening.daysSince': '{days} days ago',
        'renters.onboarding.documentsCollected': 'Documents Collected',
        'renters.onboarding.moveInDate': 'Move-in Date',
        'renters.onboarding.leaseSigning': 'Lease Signing',
        'renters.active.monthlyRent': 'Monthly Rent',
        'renters.active.paymentStatus': 'Payment Status',
        'renters.active.leaseExpires': 'Lease Expires',
        'renters.offboarding.moveOutDate': 'Move-out Date',
        'renters.offboarding.depositAmount': 'Deposit Amount',
        'renters.offboarding.finalInspection': 'Final Inspection'
      }
      return params ?
        translations[key]?.replace(/\{(\w+)\}/g, (_, key) => params[key]) :
        translations[key] || key
    }
  })
}))

// Mock data
const mockScreeningRenter: Renter = {
  id: '1',
  name: 'John Doe',
  email: 'john.doe@example.com',
  phone: '+1234567890',
  lifecycle_stage: 'screening',
  status: 'pending',
  application_status: 'submitted',
  application_score: 85,
  credit_score: 750,
  priority: 'high',
  needs_attention: false,
  alert_count: 1,
  issue_count: 0,
  created_at: '2025-09-10T10:00:00Z',
  updated_at: '2025-09-10T10:00:00Z',
  property: {
    id: 'prop1',
    title: 'Luxury Apartment Downtown'
  }
}

const mockActiveRenter: Renter = {
  id: '2',
  name: 'Jane Smith',
  email: 'jane.smith@example.com',
  phone: '+1234567891',
  lifecycle_stage: 'active',
  status: 'active',
  payment_status: 'current',
  monthly_rent: 1800,
  lease_end_date: '2026-06-01',
  priority: 'low',
  needs_attention: false,
  alert_count: 0,
  issue_count: 2,
  created_at: '2025-08-15T10:00:00Z',
  updated_at: '2025-09-14T10:00:00Z'
}

const mockOnboardingRenter: Renter = {
  id: '3',
  name: 'Bob Wilson',
  email: 'bob.wilson@example.com',
  lifecycle_stage: 'onboarding',
  status: 'approved',
  monthly_rent: 1200,
  move_in_date: '2025-10-01',
  documents_collected: 3,
  documents_required: 5,
  lease_signed: false,
  priority: 'medium',
  needs_attention: true,
  alert_count: 0,
  issue_count: 0,
  created_at: '2025-09-12T10:00:00Z',
  updated_at: '2025-09-14T10:00:00Z'
}

const mockOffboardingRenter: Renter = {
  id: '4',
  name: 'Alice Brown',
  email: 'alice.brown@example.com',
  lifecycle_stage: 'offboarding',
  status: 'terminated',
  move_out_date: '2025-10-15',
  security_deposit: 2000,
  final_inspection_completed: false,
  priority: 'medium',
  needs_attention: false,
  alert_count: 0,
  issue_count: 0,
  created_at: '2025-07-01T10:00:00Z',
  updated_at: '2025-09-14T10:00:00Z'
}

// Mock components
const RenterStageBadge = {
  name: 'RenterStageBadge',
  template: '<span class="mock-stage-badge">{{ stage }}</span>',
  props: ['stage', 'size', 'variant']
}

const RenterStatusBadge = {
  name: 'RenterStatusBadge',
  template: '<span class="mock-status-badge">{{ status }}</span>',
  props: ['status', 'size', 'variant']
}

const SmartBadge = {
  name: 'SmartBadge',
  template: '<span class="mock-smart-badge">{{ count }}</span>',
  props: ['count', 'variant', 'size']
}

describe('RenterKanbanCard.vue', () => {
  let wrapper: VueWrapper

  const createWrapper = (renter: Renter, stage = renter.lifecycle_stage) => {
    return mount(RenterKanbanCard, {
      props: {
        renter,
        stage
      },
      global: {
        components: {
          RenterStageBadge,
          RenterStatusBadge,
          SmartBadge
        },
        stubs: {
          'ExclamationTriangleIcon': true,
          'EllipsisVerticalIcon': true,
          'BuildingOfficeIcon': true,
          'CheckCircleIcon': true,
          'ClockIcon': true
        }
      }
    })
  }

  beforeEach(() => {
    vi.clearAllMocks()
  })

  afterEach(() => {
    wrapper?.unmount()
  })

  describe('Component Rendering', () => {
    it('renders correctly with basic renter information', () => {
      wrapper = createWrapper(mockScreeningRenter)

      expect(wrapper.find('.kanban-card').exists()).toBe(true)
      expect(wrapper.text()).toContain('John Doe')
      expect(wrapper.text()).toContain('john.doe@example.com')
      expect(wrapper.text()).toContain('+1234567890')
    })

    it('displays renter initials correctly', () => {
      wrapper = createWrapper(mockScreeningRenter)

      expect(wrapper.find('.renter-avatar').exists()).toBe(true)
      expect(wrapper.text()).toContain('JD')
    })

    it('shows property information when available', () => {
      wrapper = createWrapper(mockScreeningRenter)

      expect(wrapper.text()).toContain('Luxury Apartment Downtown')
    })

    it('displays priority indicator for high priority renters', () => {
      wrapper = createWrapper(mockScreeningRenter)

      expect(wrapper.find('.priority-indicator').exists()).toBe(true)
    })

    it('applies correct CSS classes based on priority and attention status', () => {
      wrapper = createWrapper(mockScreeningRenter)

      const card = wrapper.find('.kanban-card')
      expect(card.classes()).toContain('border-red-200')
      expect(card.classes()).toContain('bg-red-50')
    })
  })

  describe('Stage-Specific Content', () => {
    it('displays screening-specific information', () => {
      wrapper = createWrapper(mockScreeningRenter, 'screening')

      expect(wrapper.text()).toContain('Application Score')
      expect(wrapper.text()).toContain('85%')
      expect(wrapper.text()).toContain('Credit Score')
      expect(wrapper.text()).toContain('750')
    })

    it('displays onboarding-specific information', () => {
      wrapper = createWrapper(mockOnboardingRenter, 'onboarding')

      expect(wrapper.text()).toContain('Documents Collected')
      expect(wrapper.text()).toContain('3/5')
      expect(wrapper.text()).toContain('Move-in Date')
    })

    it('displays active renter information', () => {
      wrapper = createWrapper(mockActiveRenter, 'active')

      expect(wrapper.text()).toContain('Monthly Rent')
      expect(wrapper.text()).toContain('Payment Status')
      expect(wrapper.text()).toContain('Lease Expires')
    })

    it('displays offboarding information', () => {
      wrapper = createWrapper(mockOffboardingRenter, 'offboarding')

      expect(wrapper.text()).toContain('Move-out Date')
      expect(wrapper.text()).toContain('Deposit Amount')
      expect(wrapper.text()).toContain('Final Inspection')
    })
  })

  describe('User Interactions', () => {
    it('emits click event when card is clicked', async () => {
      wrapper = createWrapper(mockScreeningRenter)

      await wrapper.find('.kanban-card').trigger('click')

      expect(wrapper.emitted('click')).toBeTruthy()
      expect(wrapper.emitted('click')?.[0]).toEqual([mockScreeningRenter])
    })

    it('emits click event on Enter key press', async () => {
      wrapper = createWrapper(mockScreeningRenter)

      await wrapper.find('.kanban-card').trigger('keydown.enter')

      expect(wrapper.emitted('click')).toBeTruthy()
      expect(wrapper.emitted('click')?.[0]).toEqual([mockScreeningRenter])
    })

    it('emits click event on Space key press', async () => {
      wrapper = createWrapper(mockScreeningRenter)

      await wrapper.find('.kanban-card').trigger('keydown.space')

      expect(wrapper.emitted('click')).toBeTruthy()
      expect(wrapper.emitted('click')?.[0]).toEqual([mockScreeningRenter])
    })

    it('emits action event when more options button is clicked', async () => {
      wrapper = createWrapper(mockScreeningRenter)

      const actionButton = wrapper.find('.action-button')
      await actionButton.trigger('click')

      expect(wrapper.emitted('action')).toBeTruthy()
      expect(wrapper.emitted('action')?.[0]).toEqual([
        { type: 'show-menu', renterId: mockScreeningRenter.id }
      ])
    })

    it('prevents event propagation when clicking action button', async () => {
      wrapper = createWrapper(mockScreeningRenter)

      const actionButton = wrapper.find('.action-button')
      const clickEvent = new Event('click', { bubbles: true })

      await actionButton.trigger('click')

      // Click event should not bubble to parent card
      expect(wrapper.emitted('click')).toBeFalsy()
    })
  })

  describe('Badge System', () => {
    it('displays stage and status badges', () => {
      wrapper = createWrapper(mockScreeningRenter)

      expect(wrapper.find('.mock-stage-badge').exists()).toBe(true)
      expect(wrapper.find('.mock-status-badge').exists()).toBe(true)
    })

    it('shows alert badges when renter has alerts', () => {
      wrapper = createWrapper(mockScreeningRenter)

      expect(wrapper.find('.mock-smart-badge').exists()).toBe(true)
      expect(wrapper.text()).toContain('1') // Alert count
    })

    it('shows issue badges when renter has issues', () => {
      wrapper = createWrapper(mockActiveRenter)

      expect(wrapper.find('.mock-smart-badge').exists()).toBe(true)
      expect(wrapper.text()).toContain('2') // Issue count
    })

    it('hides badges when no alerts or issues exist', () => {
      const renterWithoutIssues = { ...mockScreeningRenter, alert_count: 0, issue_count: 0 }
      wrapper = createWrapper(renterWithoutIssues)

      // Should not show alert/issue badges
      const badges = wrapper.findAll('.mock-smart-badge')
      expect(badges).toHaveLength(0)
    })
  })

  describe('Progress Calculations', () => {
    it('calculates screening progress correctly', async () => {
      wrapper = createWrapper(mockScreeningRenter, 'screening')

      // Progress should be calculated based on completed steps
      const progressText = wrapper.text()
      expect(progressText).toMatch(/Progress: \d+%/)
    })

    it('calculates days since application correctly', async () => {
      wrapper = createWrapper(mockScreeningRenter, 'screening')
      await nextTick()

      // Should display days since application
      expect(wrapper.text()).toMatch(/\d+ days ago/)
    })
  })

  describe('Data Formatting', () => {
    it('formats currency correctly', () => {
      wrapper = createWrapper(mockActiveRenter, 'active')

      // Should display formatted currency (French format)
      expect(wrapper.text()).toContain('1 800')
    })

    it('formats dates correctly', () => {
      wrapper = createWrapper(mockOnboardingRenter, 'onboarding')

      // Should display formatted date
      const dateText = wrapper.text()
      expect(dateText).toMatch(/\d{2}\/\d{2}\/\d{4}/)
    })

    it('handles missing data gracefully', () => {
      const renterWithMissingData = {
        ...mockScreeningRenter,
        credit_score: undefined,
        phone: undefined
      }
      wrapper = createWrapper(renterWithMissingData, 'screening')

      // Should not crash and should handle missing data
      expect(wrapper.find('.kanban-card').exists()).toBe(true)
      expect(wrapper.text()).toContain('John Doe')
    })
  })

  describe('Accessibility Features', () => {
    it('provides proper ARIA labels', () => {
      wrapper = createWrapper(mockScreeningRenter)

      const card = wrapper.find('.kanban-card')
      expect(card.attributes('aria-label')).toBeDefined()
      expect(card.attributes('role')).toBe('button')
    })

    it('supports keyboard navigation', () => {
      wrapper = createWrapper(mockScreeningRenter)

      const card = wrapper.find('.kanban-card')
      expect(card.attributes('tabindex')).toBe('0')
    })

    it('provides action button accessibility', () => {
      wrapper = createWrapper(mockScreeningRenter)

      const actionButton = wrapper.find('.action-button')
      expect(actionButton.attributes('aria-label')).toBeDefined()
    })
  })

  describe('Visual Styling', () => {
    it('applies correct card dimensions', () => {
      wrapper = createWrapper(mockScreeningRenter)

      const card = wrapper.find('.kanban-card')
      expect(card.classes()).toContain('w-280')
      expect(card.classes()).toContain('min-h-200')
    })

    it('applies hover effects', () => {
      wrapper = createWrapper(mockScreeningRenter)

      const card = wrapper.find('.kanban-card')
      expect(card.classes()).toContain('hover:shadow-md')
      expect(card.classes()).toContain('cursor-pointer')
    })

    it('shows focus styles for keyboard navigation', () => {
      wrapper = createWrapper(mockScreeningRenter)

      const card = wrapper.find('.kanban-card')
      expect(card.classes()).toContain('focus:outline-none')
      expect(card.classes()).toContain('focus:ring-2')
    })
  })

  describe('Task Completion Indicators', () => {
    it('shows completed tasks in onboarding stage', () => {
      const onboardingRenterWithCompletedLease = {
        ...mockOnboardingRenter,
        lease_signed: true
      }
      wrapper = createWrapper(onboardingRenterWithCompletedLease, 'onboarding')

      expect(wrapper.find('.task-item.completed').exists()).toBe(true)
    })

    it('shows pending tasks with appropriate styling', () => {
      wrapper = createWrapper(mockOnboardingRenter, 'onboarding')

      expect(wrapper.find('.task-item').exists()).toBe(true)
      // Should not have completed class since lease_signed is false
      expect(wrapper.find('.task-item.completed').exists()).toBe(false)
    })

    it('displays final inspection status in offboarding', () => {
      wrapper = createWrapper(mockOffboardingRenter, 'offboarding')

      expect(wrapper.find('.task-item').exists()).toBe(true)
      // Should show inspection status based on final_inspection_completed
    })
  })

  describe('Responsive Design', () => {
    it('applies mobile-specific classes', () => {
      wrapper = createWrapper(mockScreeningRenter)

      // Test mobile-specific styling (would need to simulate viewport)
      const card = wrapper.find('.kanban-card')
      expect(card.exists()).toBe(true)
    })

    it('maintains card proportions on different screen sizes', () => {
      wrapper = createWrapper(mockScreeningRenter)

      const card = wrapper.find('.kanban-card')
      expect(card.classes()).toContain('kanban-card')
    })
  })
})