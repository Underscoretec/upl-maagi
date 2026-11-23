/**
 * Unit Tests for useSmartBadges Composable
 * 
 * Tests the smart badge system that provides real-time badge data
 * for the enhanced renter navigation system.
 */

import { describe, it, expect, beforeEach, vi, type MockedFunction } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { useSmartBadges } from '../useSmartBadges'
import { usePayments } from '../usePayments'
import { useRenterContext } from '../useRenterContext'
import { useMaintenance } from '../useMaintenance'
import { useCommunication } from '../useCommunication'

// Mock all the composables that useSmartBadges depends on
vi.mock('../usePayments')
vi.mock('../useRenterContext')
vi.mock('../useMaintenance')
vi.mock('../useCommunication')

const mockUsePayments = usePayments as MockedFunction<typeof usePayments>
const mockUseRenterContext = useRenterContext as MockedFunction<typeof useRenterContext>
const mockUseMaintenance = useMaintenance as MockedFunction<typeof useMaintenance>
const mockUseCommunication = useCommunication as MockedFunction<typeof useCommunication>

describe('useSmartBadges', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
  })

  describe('Payment Badge Logic', () => {
    it('should return urgent badge for overdue payments', () => {
      // Mock payments composable with overdue payments
      mockUsePayments.mockReturnValue({
        hasOverduePayments: { value: true },
        hasDuePayments: { value: false },
        state: {
          upcoming_payments: [
            { id: '1', is_overdue: true, amount: { amount: 1500, currency: 'CAD' } },
            { id: '2', is_overdue: true, amount: { amount: 800, currency: 'CAD' } }
          ]
        },
        nextPaymentDue: { value: null }
      } as any)

      // Mock other composables with minimal data
      mockUseRenterContext.mockReturnValue({
        data: { lease_context: { days_to_renewal: -1 } },
        hasActiveMaintenanceRequests: { value: false },
        hasUnreadCommunications: { value: false },
        urgentItems: { value: [] }
      } as any)

      mockUseMaintenance.mockReturnValue({
        activeRequests: { value: [] },
        pendingRequests: { value: [] },
        emergencyRequests: { value: [] }
      } as any)

      mockUseCommunication.mockReturnValue({
        totalUnreadCount: { value: 0 },
        hasUrgentCommunications: { value: false },
        unreadNotifications: { value: [] },
        unreadMessages: { value: [] },
        urgentNotifications: { value: [] }
      } as any)

      const { paymentBadge, getBadgeForPillar } = useSmartBadges()

      expect(paymentBadge.value).toEqual({
        count: 2,
        priority: 'urgent',
        type: 'error',
        pulsing: true
      })

      expect(getBadgeForPillar('rentPayment')).toEqual({
        count: 2,
        priority: 'urgent',
        type: 'error',
        pulsing: true
      })
    })

    it('should return high priority badge for due soon payments', () => {
      mockUsePayments.mockReturnValue({
        hasOverduePayments: { value: false },
        hasDuePayments: { value: true },
        state: {
          upcoming_payments: [
            { id: '1', is_overdue: false, days_until_due: 3, amount: { amount: 1500, currency: 'CAD' } },
            { id: '2', is_overdue: false, days_until_due: 7, amount: { amount: 800, currency: 'CAD' } }
          ]
        },
        nextPaymentDue: { value: null }
      } as any)

      // Mock other composables with minimal data
      mockUseRenterContext.mockReturnValue({
        data: { lease_context: { days_to_renewal: -1 } },
        hasActiveMaintenanceRequests: { value: false },
        hasUnreadCommunications: { value: false },
        urgentItems: { value: [] }
      } as any)

      mockUseMaintenance.mockReturnValue({
        activeRequests: { value: [] },
        pendingRequests: { value: [] },
        emergencyRequests: { value: [] }
      } as any)

      mockUseCommunication.mockReturnValue({
        totalUnreadCount: { value: 0 },
        hasUrgentCommunications: { value: false },
        unreadNotifications: { value: [] },
        unreadMessages: { value: [] },
        urgentNotifications: { value: [] }
      } as any)

      const { paymentBadge } = useSmartBadges()

      expect(paymentBadge.value).toEqual({
        count: 2,
        priority: 'high',
        type: 'warning',
        pulsing: false
      })
    })

    it('should return normal badge for upcoming payments', () => {
      mockUsePayments.mockReturnValue({
        hasOverduePayments: { value: false },
        hasDuePayments: { value: false },
        state: {
          upcoming_payments: [
            { id: '1', is_overdue: false, days_until_due: 15, amount: { amount: 1500, currency: 'CAD' } }
          ]
        },
        nextPaymentDue: { value: null }
      } as any)

      // Mock other composables with minimal data
      mockUseRenterContext.mockReturnValue({
        data: { lease_context: { days_to_renewal: -1 } },
        hasActiveMaintenanceRequests: { value: false },
        hasUnreadCommunications: { value: false },
        urgentItems: { value: [] }
      } as any)

      mockUseMaintenance.mockReturnValue({
        activeRequests: { value: [] },
        pendingRequests: { value: [] },
        emergencyRequests: { value: [] }
      } as any)

      mockUseCommunication.mockReturnValue({
        totalUnreadCount: { value: 0 },
        hasUrgentCommunications: { value: false },
        unreadNotifications: { value: [] },
        unreadMessages: { value: [] },
        urgentNotifications: { value: [] }
      } as any)

      const { paymentBadge } = useSmartBadges()

      expect(paymentBadge.value).toEqual({
        count: 1,
        priority: 'normal',
        type: 'info',
        pulsing: false
      })
    })

    it('should return null when no upcoming payments', () => {
      mockUsePayments.mockReturnValue({
        hasOverduePayments: { value: false },
        hasDuePayments: { value: false },
        state: { upcoming_payments: [] },
        nextPaymentDue: { value: null }
      } as any)

      // Mock other composables with minimal data
      mockUseRenterContext.mockReturnValue({
        data: { lease_context: { days_to_renewal: -1 } },
        hasActiveMaintenanceRequests: { value: false },
        hasUnreadCommunications: { value: false },
        urgentItems: { value: [] }
      } as any)

      mockUseMaintenance.mockReturnValue({
        activeRequests: { value: [] },
        pendingRequests: { value: [] },
        emergencyRequests: { value: [] }
      } as any)

      mockUseCommunication.mockReturnValue({
        totalUnreadCount: { value: 0 },
        hasUrgentCommunications: { value: false },
        unreadNotifications: { value: [] },
        unreadMessages: { value: [] },
        urgentNotifications: { value: [] }
      } as any)

      const { paymentBadge } = useSmartBadges()

      expect(paymentBadge.value).toBe(null)
    })
  })

  describe('Maintenance Badge Logic', () => {
    it('should return urgent badge for emergency requests', () => {
      mockUsePayments.mockReturnValue({
        hasOverduePayments: { value: false },
        hasDuePayments: { value: false },
        state: { upcoming_payments: [] },
        nextPaymentDue: { value: null }
      } as any)

      mockUseRenterContext.mockReturnValue({
        data: { lease_context: { days_to_renewal: -1 } },
        hasActiveMaintenanceRequests: { value: false },
        hasUnreadCommunications: { value: false },
        urgentItems: { value: [] }
      } as any)

      mockUseMaintenance.mockReturnValue({
        activeRequests: { value: [{ id: '1', status: 'open', category: 'plumbing' }] },
        pendingRequests: { value: [] },
        emergencyRequests: { value: [
          { id: '2', status: 'open', category: 'emergency', priority: 'urgent' },
          { id: '3', status: 'open', category: 'emergency', priority: 'urgent' }
        ] }
      } as any)

      mockUseCommunication.mockReturnValue({
        totalUnreadCount: { value: 0 },
        hasUrgentCommunications: { value: false },
        unreadNotifications: { value: [] },
        unreadMessages: { value: [] },
        urgentNotifications: { value: [] }
      } as any)

      const { maintenanceBadge, getBadgeForPillar } = useSmartBadges()

      expect(maintenanceBadge.value).toEqual({
        count: 2,
        priority: 'urgent',
        type: 'error',
        pulsing: true
      })

      expect(getBadgeForPillar('maintenanceSupport')).toEqual({
        count: 2,
        priority: 'urgent',
        type: 'error',
        pulsing: true
      })
    })

    it('should return high priority badge for active requests', () => {
      mockUsePayments.mockReturnValue({
        hasOverduePayments: { value: false },
        hasDuePayments: { value: false },
        state: { upcoming_payments: [] },
        nextPaymentDue: { value: null }
      } as any)

      mockUseRenterContext.mockReturnValue({
        data: { lease_context: { days_to_renewal: -1 } },
        hasActiveMaintenanceRequests: { value: true },
        hasUnreadCommunications: { value: false },
        urgentItems: { value: [] }
      } as any)

      mockUseMaintenance.mockReturnValue({
        activeRequests: { value: [
          { id: '1', status: 'in_progress', category: 'plumbing' },
          { id: '2', status: 'open', category: 'electrical' }
        ] },
        pendingRequests: { value: [] },
        emergencyRequests: { value: [] }
      } as any)

      mockUseCommunication.mockReturnValue({
        totalUnreadCount: { value: 0 },
        hasUrgentCommunications: { value: false },
        unreadNotifications: { value: [] },
        unreadMessages: { value: [] },
        urgentNotifications: { value: [] }
      } as any)

      const { maintenanceBadge } = useSmartBadges()

      expect(maintenanceBadge.value).toEqual({
        count: 2,
        priority: 'high',
        type: 'warning',
        pulsing: false
      })
    })

    it('should return normal badge for pending requests', () => {
      mockUsePayments.mockReturnValue({
        hasOverduePayments: { value: false },
        hasDuePayments: { value: false },
        state: { upcoming_payments: [] },
        nextPaymentDue: { value: null }
      } as any)

      mockUseRenterContext.mockReturnValue({
        data: { lease_context: { days_to_renewal: -1 } },
        hasActiveMaintenanceRequests: { value: false },
        hasUnreadCommunications: { value: false },
        urgentItems: { value: [] }
      } as any)

      mockUseMaintenance.mockReturnValue({
        activeRequests: { value: [] },
        pendingRequests: { value: [
          { id: '1', status: 'pending', category: 'general' }
        ] },
        emergencyRequests: { value: [] }
      } as any)

      mockUseCommunication.mockReturnValue({
        totalUnreadCount: { value: 0 },
        hasUrgentCommunications: { value: false },
        unreadNotifications: { value: [] },
        unreadMessages: { value: [] },
        urgentNotifications: { value: [] }
      } as any)

      const { maintenanceBadge } = useSmartBadges()

      expect(maintenanceBadge.value).toEqual({
        count: 1,
        priority: 'normal',
        type: 'info',
        pulsing: false
      })
    })

    it('should return null when no maintenance requests', () => {
      mockUsePayments.mockReturnValue({
        hasOverduePayments: { value: false },
        hasDuePayments: { value: false },
        state: { upcoming_payments: [] },
        nextPaymentDue: { value: null }
      } as any)

      mockUseRenterContext.mockReturnValue({
        data: { lease_context: { days_to_renewal: -1 } },
        hasActiveMaintenanceRequests: { value: false },
        hasUnreadCommunications: { value: false },
        urgentItems: { value: [] }
      } as any)

      mockUseMaintenance.mockReturnValue({
        activeRequests: { value: [] },
        pendingRequests: { value: [] },
        emergencyRequests: { value: [] }
      } as any)

      mockUseCommunication.mockReturnValue({
        totalUnreadCount: { value: 0 },
        hasUrgentCommunications: { value: false },
        unreadNotifications: { value: [] },
        unreadMessages: { value: [] },
        urgentNotifications: { value: [] }
      } as any)

      const { maintenanceBadge } = useSmartBadges()

      expect(maintenanceBadge.value).toBe(null)
    })
  })

  describe('Communication Badge Logic', () => {
    it('should return urgent badge for urgent communications', () => {
      mockUsePayments.mockReturnValue({
        hasOverduePayments: { value: false },
        hasDuePayments: { value: false },
        state: { upcoming_payments: [] },
        nextPaymentDue: { value: null }
      } as any)

      mockUseRenterContext.mockReturnValue({
        data: { lease_context: { days_to_renewal: -1 } },
        hasActiveMaintenanceRequests: { value: false },
        hasUnreadCommunications: { value: true },
        urgentItems: { value: [] }
      } as any)

      mockUseMaintenance.mockReturnValue({
        activeRequests: { value: [] },
        pendingRequests: { value: [] },
        emergencyRequests: { value: [] }
      } as any)

      mockUseCommunication.mockReturnValue({
        totalUnreadCount: { value: 5 },
        hasUrgentCommunications: { value: true },
        unreadNotifications: { value: [
          { id: '1', title: 'Normal notification', priority: 'normal', is_read: false },
          { id: '2', title: 'High priority notification', priority: 'high', is_read: false }
        ] },
        unreadMessages: { value: [] },
        urgentNotifications: { value: [
          { id: '3', title: 'Urgent notification', priority: 'urgent', is_read: false },
          { id: '4', title: 'Another urgent notification', priority: 'urgent', is_read: false }
        ] }
      } as any)

      const { communicationBadge, getBadgeForPillar } = useSmartBadges()

      expect(communicationBadge.value).toEqual({
        count: 2,
        priority: 'urgent',
        type: 'error',
        pulsing: true
      })

      expect(getBadgeForPillar('communication')).toEqual({
        count: 2,
        priority: 'urgent',
        type: 'error',
        pulsing: true
      })
    })

    it('should return high priority badge for high priority communications', () => {
      mockUsePayments.mockReturnValue({
        hasOverduePayments: { value: false },
        hasDuePayments: { value: false },
        state: { upcoming_payments: [] },
        nextPaymentDue: { value: null }
      } as any)

      mockUseRenterContext.mockReturnValue({
        data: { lease_context: { days_to_renewal: -1 } },
        hasActiveMaintenanceRequests: { value: false },
        hasUnreadCommunications: { value: true },
        urgentItems: { value: [] }
      } as any)

      mockUseMaintenance.mockReturnValue({
        activeRequests: { value: [] },
        pendingRequests: { value: [] },
        emergencyRequests: { value: [] }
      } as any)

      mockUseCommunication.mockReturnValue({
        totalUnreadCount: { value: 3 },
        hasUrgentCommunications: { value: false },
        unreadNotifications: { value: [
          { id: '1', title: 'High priority notification', priority: 'high', is_read: false },
          { id: '2', title: 'Normal notification', priority: 'normal', is_read: false }
        ] },
        unreadMessages: { value: [
          { id: '3', title: 'Regular message', priority: 'normal', is_read: false }
        ] },
        urgentNotifications: { value: [] }
      } as any)

      const { communicationBadge } = useSmartBadges()

      expect(communicationBadge.value).toEqual({
        count: 3,
        priority: 'high',
        type: 'warning',
        pulsing: true
      })
    })

    it('should return normal badge for regular communications', () => {
      mockUsePayments.mockReturnValue({
        hasOverduePayments: { value: false },
        hasDuePayments: { value: false },
        state: { upcoming_payments: [] },
        nextPaymentDue: { value: null }
      } as any)

      mockUseRenterContext.mockReturnValue({
        data: { lease_context: { days_to_renewal: -1 } },
        hasActiveMaintenanceRequests: { value: false },
        hasUnreadCommunications: { value: true },
        urgentItems: { value: [] }
      } as any)

      mockUseMaintenance.mockReturnValue({
        activeRequests: { value: [] },
        pendingRequests: { value: [] },
        emergencyRequests: { value: [] }
      } as any)

      mockUseCommunication.mockReturnValue({
        totalUnreadCount: { value: 2 },
        hasUrgentCommunications: { value: false },
        unreadNotifications: { value: [
          { id: '1', title: 'Normal notification', priority: 'normal', is_read: false }
        ] },
        unreadMessages: { value: [
          { id: '2', title: 'Regular message', priority: 'normal', is_read: false }
        ] },
        urgentNotifications: { value: [] }
      } as any)

      const { communicationBadge } = useSmartBadges()

      expect(communicationBadge.value).toEqual({
        count: 2,
        priority: 'normal',
        type: 'info',
        pulsing: false
      })
    })

    it('should return null when no unread communications', () => {
      mockUsePayments.mockReturnValue({
        hasOverduePayments: { value: false },
        hasDuePayments: { value: false },
        state: { upcoming_payments: [] },
        nextPaymentDue: { value: null }
      } as any)

      mockUseRenterContext.mockReturnValue({
        data: { lease_context: { days_to_renewal: -1 } },
        hasActiveMaintenanceRequests: { value: false },
        hasUnreadCommunications: { value: false },
        urgentItems: { value: [] }
      } as any)

      mockUseMaintenance.mockReturnValue({
        activeRequests: { value: [] },
        pendingRequests: { value: [] },
        emergencyRequests: { value: [] }
      } as any)

      mockUseCommunication.mockReturnValue({
        totalUnreadCount: { value: 0 },
        hasUrgentCommunications: { value: false },
        unreadNotifications: { value: [] },
        unreadMessages: { value: [] },
        urgentNotifications: { value: [] }
      } as any)

      const { communicationBadge } = useSmartBadges()

      expect(communicationBadge.value).toBe(null)
    })
  })

  describe('Lease Badge Logic', () => {
    it('should return urgent badge for lease renewal within 30 days', () => {
      mockUsePayments.mockReturnValue({
        hasOverduePayments: { value: false },
        hasDuePayments: { value: false },
        state: { upcoming_payments: [] },
        nextPaymentDue: { value: null }
      } as any)

      mockUseRenterContext.mockReturnValue({
        data: { lease_context: { days_to_renewal: 15 } },
        hasActiveMaintenanceRequests: { value: false },
        hasUnreadCommunications: { value: false },
        urgentItems: { value: [] }
      } as any)

      mockUseMaintenance.mockReturnValue({
        activeRequests: { value: [] },
        pendingRequests: { value: [] },
        emergencyRequests: { value: [] }
      } as any)

      mockUseCommunication.mockReturnValue({
        totalUnreadCount: { value: 0 },
        hasUrgentCommunications: { value: false },
        unreadNotifications: { value: [] },
        unreadMessages: { value: [] },
        urgentNotifications: { value: [] }
      } as any)

      const { leaseBadge, getBadgeForPillar } = useSmartBadges()

      expect(leaseBadge.value).toEqual({
        count: 15,
        priority: 'urgent',
        type: 'error',
        pulsing: true,
        suffix: 'days'
      })

      expect(getBadgeForPillar('leaseLifecycle')).toEqual({
        count: 15,
        priority: 'urgent',
        type: 'error',
        pulsing: true,
        suffix: 'days'
      })
    })

    it('should return high priority badge for lease renewal 31-60 days', () => {
      mockUsePayments.mockReturnValue({
        hasOverduePayments: { value: false },
        hasDuePayments: { value: false },
        state: { upcoming_payments: [] },
        nextPaymentDue: { value: null }
      } as any)

      mockUseRenterContext.mockReturnValue({
        data: { lease_context: { days_to_renewal: 45 } },
        hasActiveMaintenanceRequests: { value: false },
        hasUnreadCommunications: { value: false },
        urgentItems: { value: [] }
      } as any)

      mockUseMaintenance.mockReturnValue({
        activeRequests: { value: [] },
        pendingRequests: { value: [] },
        emergencyRequests: { value: [] }
      } as any)

      mockUseCommunication.mockReturnValue({
        totalUnreadCount: { value: 0 },
        hasUrgentCommunications: { value: false },
        unreadNotifications: { value: [] },
        unreadMessages: { value: [] },
        urgentNotifications: { value: [] }
      } as any)

      const { leaseBadge } = useSmartBadges()

      expect(leaseBadge.value).toEqual({
        count: 45,
        priority: 'high',
        type: 'warning',
        pulsing: false,
        suffix: 'days'
      })
    })

    it('should return normal badge for lease renewal 61-90 days', () => {
      mockUsePayments.mockReturnValue({
        hasOverduePayments: { value: false },
        hasDuePayments: { value: false },
        state: { upcoming_payments: [] },
        nextPaymentDue: { value: null }
      } as any)

      mockUseRenterContext.mockReturnValue({
        data: { lease_context: { days_to_renewal: 75 } },
        hasActiveMaintenanceRequests: { value: false },
        hasUnreadCommunications: { value: false },
        urgentItems: { value: [] }
      } as any)

      mockUseMaintenance.mockReturnValue({
        activeRequests: { value: [] },
        pendingRequests: { value: [] },
        emergencyRequests: { value: [] }
      } as any)

      mockUseCommunication.mockReturnValue({
        totalUnreadCount: { value: 0 },
        hasUrgentCommunications: { value: false },
        unreadNotifications: { value: [] },
        unreadMessages: { value: [] },
        urgentNotifications: { value: [] }
      } as any)

      const { leaseBadge } = useSmartBadges()

      expect(leaseBadge.value).toEqual({
        count: 75,
        priority: 'normal',
        type: 'info',
        pulsing: false,
        suffix: 'days'
      })
    })

    it('should return null when lease renewal is far away', () => {
      mockUsePayments.mockReturnValue({
        hasOverduePayments: { value: false },
        hasDuePayments: { value: false },
        state: { upcoming_payments: [] },
        nextPaymentDue: { value: null }
      } as any)

      mockUseRenterContext.mockReturnValue({
        data: { lease_context: { days_to_renewal: 120 } },
        hasActiveMaintenanceRequests: { value: false },
        hasUnreadCommunications: { value: false },
        urgentItems: { value: [] }
      } as any)

      mockUseMaintenance.mockReturnValue({
        activeRequests: { value: [] },
        pendingRequests: { value: [] },
        emergencyRequests: { value: [] }
      } as any)

      mockUseCommunication.mockReturnValue({
        totalUnreadCount: { value: 0 },
        hasUrgentCommunications: { value: false },
        unreadNotifications: { value: [] },
        unreadMessages: { value: [] },
        urgentNotifications: { value: [] }
      } as any)

      const { leaseBadge } = useSmartBadges()

      expect(leaseBadge.value).toBe(null)
    })
  })

  describe('Emergency Badge Logic', () => {
    it('should return urgent badge for emergency requests', () => {
      mockUsePayments.mockReturnValue({
        hasOverduePayments: { value: false },
        hasDuePayments: { value: false },
        state: { upcoming_payments: [] },
        nextPaymentDue: { value: null }
      } as any)

      mockUseRenterContext.mockReturnValue({
        data: { lease_context: { days_to_renewal: -1 } },
        hasActiveMaintenanceRequests: { value: false },
        hasUnreadCommunications: { value: false },
        urgentItems: { value: [] }
      } as any)

      mockUseMaintenance.mockReturnValue({
        activeRequests: { value: [] },
        pendingRequests: { value: [] },
        emergencyRequests: { value: [
          { id: '1', status: 'open', category: 'emergency', priority: 'urgent' }
        ] }
      } as any)

      mockUseCommunication.mockReturnValue({
        totalUnreadCount: { value: 0 },
        hasUrgentCommunications: { value: false },
        unreadNotifications: { value: [] },
        unreadMessages: { value: [] },
        urgentNotifications: { value: [] }
      } as any)

      const { emergencyBadge } = useSmartBadges()

      expect(emergencyBadge.value).toEqual({
        count: 1,
        priority: 'urgent',
        type: 'error',
        pulsing: true
      })
    })

    it('should return null when no emergency requests', () => {
      mockUsePayments.mockReturnValue({
        hasOverduePayments: { value: false },
        hasDuePayments: { value: false },
        state: { upcoming_payments: [] },
        nextPaymentDue: { value: null }
      } as any)

      mockUseRenterContext.mockReturnValue({
        data: { lease_context: { days_to_renewal: -1 } },
        hasActiveMaintenanceRequests: { value: false },
        hasUnreadCommunications: { value: false },
        urgentItems: { value: [] }
      } as any)

      mockUseMaintenance.mockReturnValue({
        activeRequests: { value: [] },
        pendingRequests: { value: [] },
        emergencyRequests: { value: [] }
      } as any)

      mockUseCommunication.mockReturnValue({
        totalUnreadCount: { value: 0 },
        hasUrgentCommunications: { value: false },
        unreadNotifications: { value: [] },
        unreadMessages: { value: [] },
        urgentNotifications: { value: [] }
      } as any)

      const { emergencyBadge } = useSmartBadges()

      expect(emergencyBadge.value).toBe(null)
    })
  })

  describe('Auto-Expansion Logic', () => {
    it('should auto-expand sections with urgent or high priority badges', () => {
      mockUsePayments.mockReturnValue({
        hasOverduePayments: { value: true },
        hasDuePayments: { value: false },
        state: {
          upcoming_payments: [
            { id: '1', is_overdue: true, amount: { amount: 1500, currency: 'CAD' } }
          ]
        },
        nextPaymentDue: { value: null }
      } as any)

      mockUseRenterContext.mockReturnValue({
        data: { lease_context: { days_to_renewal: -1 } },
        hasActiveMaintenanceRequests: { value: true },
        hasUnreadCommunications: { value: false },
        urgentItems: { value: [] }
      } as any)

      mockUseMaintenance.mockReturnValue({
        activeRequests: { value: [
          { id: '1', status: 'in_progress', category: 'plumbing' }
        ] },
        pendingRequests: { value: [] },
        emergencyRequests: { value: [] }
      } as any)

      mockUseCommunication.mockReturnValue({
        totalUnreadCount: { value: 0 },
        hasUrgentCommunications: { value: false },
        unreadNotifications: { value: [] },
        unreadMessages: { value: [] },
        urgentNotifications: { value: [] }
      } as any)

      const { shouldAutoExpand } = useSmartBadges()

      expect(shouldAutoExpand('rentPayment')).toBe(true) // Urgent payment
      expect(shouldAutoExpand('maintenanceSupport')).toBe(true) // High priority maintenance
      expect(shouldAutoExpand('communication')).toBe(false) // No communications
      expect(shouldAutoExpand('documentation')).toBe(false) // No documents
      expect(shouldAutoExpand('leaseLifecycle')).toBe(false) // No lease issues
    })

    it('should auto-expand emergency section when emergency requests exist', () => {
      mockUsePayments.mockReturnValue({
        hasOverduePayments: { value: false },
        hasDuePayments: { value: false },
        state: { upcoming_payments: [] },
        nextPaymentDue: { value: null }
      } as any)

      mockUseRenterContext.mockReturnValue({
        data: { lease_context: { days_to_renewal: -1 } },
        hasActiveMaintenanceRequests: { value: false },
        hasUnreadCommunications: { value: false },
        urgentItems: { value: [] }
      } as any)

      mockUseMaintenance.mockReturnValue({
        activeRequests: { value: [] },
        pendingRequests: { value: [] },
        emergencyRequests: { value: [
          { id: '1', status: 'open', category: 'emergency', priority: 'urgent' }
        ] }
      } as any)

      mockUseCommunication.mockReturnValue({
        totalUnreadCount: { value: 0 },
        hasUrgentCommunications: { value: false },
        unreadNotifications: { value: [] },
        unreadMessages: { value: [] },
        urgentNotifications: { value: [] }
      } as any)

      const { shouldAutoExpand } = useSmartBadges()

      expect(shouldAutoExpand('emergency')).toBe(true)
    })

    it('should not auto-expand sections with normal priority badges', () => {
      mockUsePayments.mockReturnValue({
        hasOverduePayments: { value: false },
        hasDuePayments: { value: false },
        state: {
          upcoming_payments: [
            { id: '1', is_overdue: false, days_until_due: 15, amount: { amount: 1500, currency: 'CAD' } }
          ]
        },
        nextPaymentDue: { value: null }
      } as any)

      mockUseRenterContext.mockReturnValue({
        data: { lease_context: { days_to_renewal: 75 } },
        hasActiveMaintenanceRequests: { value: false },
        hasUnreadCommunications: { value: false },
        urgentItems: { value: [] }
      } as any)

      mockUseMaintenance.mockReturnValue({
        activeRequests: { value: [] },
        pendingRequests: { value: [
          { id: '1', status: 'pending', category: 'general' }
        ] },
        emergencyRequests: { value: [] }
      } as any)

      mockUseCommunication.mockReturnValue({
        totalUnreadCount: { value: 1 },
        hasUrgentCommunications: { value: false },
        unreadNotifications: { value: [
          { id: '1', title: 'Normal notification', priority: 'normal', is_read: false }
        ] },
        unreadMessages: { value: [] },
        urgentNotifications: { value: [] }
      } as any)

      const { shouldAutoExpand } = useSmartBadges()

      expect(shouldAutoExpand('rentPayment')).toBe(false) // Normal payment
      expect(shouldAutoExpand('maintenanceSupport')).toBe(false) // Normal maintenance
      expect(shouldAutoExpand('communication')).toBe(false) // Normal communication
      expect(shouldAutoExpand('leaseLifecycle')).toBe(false) // Normal lease
    })
  })

  describe('Badge Accessor Functions', () => {
    it('should return correct badge for each pillar', () => {
      mockUsePayments.mockReturnValue({
        hasOverduePayments: { value: true },
        hasDuePayments: { value: false },
        state: {
          upcoming_payments: [
            { id: '1', is_overdue: true, amount: { amount: 1500, currency: 'CAD' } }
          ]
        },
        nextPaymentDue: { value: null }
      } as any)

      mockUseRenterContext.mockReturnValue({
        data: { lease_context: { days_to_renewal: 30 } },
        hasActiveMaintenanceRequests: { value: false },
        hasUnreadCommunications: { value: false },
        urgentItems: { value: [] }
      } as any)

      mockUseMaintenance.mockReturnValue({
        activeRequests: { value: [] },
        pendingRequests: { value: [] },
        emergencyRequests: { value: [] }
      } as any)

      mockUseCommunication.mockReturnValue({
        totalUnreadCount: { value: 3 },
        hasUrgentCommunications: { value: false },
        unreadNotifications: { value: [
          { id: '1', title: 'Normal notification', priority: 'normal', is_read: false }
        ] },
        unreadMessages: { value: [
          { id: '2', title: 'Regular message', priority: 'normal', is_read: false }
        ] },
        urgentNotifications: { value: [] }
      } as any)

      const { getBadgeForPillar } = useSmartBadges()

      // Test each pillar
      expect(getBadgeForPillar('rentPayment')).toEqual({
        count: 1,
        priority: 'urgent',
        type: 'error',
        pulsing: true
      })

      expect(getBadgeForPillar('maintenanceSupport')).toBe(null)

      expect(getBadgeForPillar('communication')).toEqual({
        count: 3,
        priority: 'normal',
        type: 'info',
        pulsing: false
      })

      expect(getBadgeForPillar('documentation')).toBe(null)

      expect(getBadgeForPillar('leaseLifecycle')).toEqual({
        count: 30,
        priority: 'urgent',
        type: 'error',
        pulsing: true,
        suffix: 'days'
      })

      expect(getBadgeForPillar('unknownPillar')).toBe(null)
    })
  })

  describe('Overall Urgency Assessment', () => {
    it('should correctly assess urgent items from renter context', () => {
      mockUsePayments.mockReturnValue({
        hasOverduePayments: { value: false },
        hasDuePayments: { value: false },
        state: { upcoming_payments: [] },
        nextPaymentDue: { value: null }
      } as any)

      mockUseRenterContext.mockReturnValue({
        data: { lease_context: { days_to_renewal: -1 } },
        hasActiveMaintenanceRequests: { value: false },
        hasUnreadCommunications: { value: false },
        urgentItems: { value: [
          { type: 'payment', priority: 'urgent', message: 'Payment overdue' },
          { type: 'maintenance', priority: 'urgent', message: 'Emergency request' }
        ] }
      } as any)

      mockUseMaintenance.mockReturnValue({
        activeRequests: { value: [] },
        pendingRequests: { value: [] },
        emergencyRequests: { value: [] }
      } as any)

      mockUseCommunication.mockReturnValue({
        totalUnreadCount: { value: 0 },
        hasUrgentCommunications: { value: false },
        unreadNotifications: { value: [] },
        unreadMessages: { value: [] },
        urgentNotifications: { value: [] }
      } as any)

      const { hasUrgentItems, totalUrgentCount, urgentItems } = useSmartBadges()

      expect(hasUrgentItems.value).toBe(true)
      expect(totalUrgentCount.value).toBe(2)
      expect(urgentItems.value).toHaveLength(2)
    })

    it('should return false when no urgent items', () => {
      mockUsePayments.mockReturnValue({
        hasOverduePayments: { value: false },
        hasDuePayments: { value: false },
        state: { upcoming_payments: [] },
        nextPaymentDue: { value: null }
      } as any)

      mockUseRenterContext.mockReturnValue({
        data: { lease_context: { days_to_renewal: -1 } },
        hasActiveMaintenanceRequests: { value: false },
        hasUnreadCommunications: { value: false },
        urgentItems: { value: [] }
      } as any)

      mockUseMaintenance.mockReturnValue({
        activeRequests: { value: [] },
        pendingRequests: { value: [] },
        emergencyRequests: { value: [] }
      } as any)

      mockUseCommunication.mockReturnValue({
        totalUnreadCount: { value: 0 },
        hasUrgentCommunications: { value: false },
        unreadNotifications: { value: [] },
        unreadMessages: { value: [] },
        urgentNotifications: { value: [] }
      } as any)

      const { hasUrgentItems, totalUrgentCount } = useSmartBadges()

      expect(hasUrgentItems.value).toBe(false)
      expect(totalUrgentCount.value).toBe(0)
    })
  })

  describe('Documents Badge Logic', () => {
    it('should return null for documents badge (not implemented yet)', () => {
      mockUsePayments.mockReturnValue({
        hasOverduePayments: { value: false },
        hasDuePayments: { value: false },
        state: { upcoming_payments: [] },
        nextPaymentDue: { value: null }
      } as any)

      mockUseRenterContext.mockReturnValue({
        data: { lease_context: { days_to_renewal: -1 } },
        hasActiveMaintenanceRequests: { value: false },
        hasUnreadCommunications: { value: false },
        urgentItems: { value: [] }
      } as any)

      mockUseMaintenance.mockReturnValue({
        activeRequests: { value: [] },
        pendingRequests: { value: [] },
        emergencyRequests: { value: [] }
      } as any)

      mockUseCommunication.mockReturnValue({
        totalUnreadCount: { value: 0 },
        hasUrgentCommunications: { value: false },
        unreadNotifications: { value: [] },
        unreadMessages: { value: [] },
        urgentNotifications: { value: [] }
      } as any)

      const { documentsBadge } = useSmartBadges()

      expect(documentsBadge.value).toBe(null)
    })
  })
})