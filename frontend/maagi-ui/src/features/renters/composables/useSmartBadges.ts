import { computed } from 'vue'
import { usePayments } from './usePayments'
import { useRenterContext } from './useRenterContext'
import { useMaintenance } from './useMaintenance'
import { useCommunication } from './useCommunication'

/**
 * Smart badges composable that provides real-time badge data
 * for the enhanced renter navigation system
 */
export function useSmartBadges() {
  // Import data from other composables
  const { 
    hasOverduePayments, 
    hasDuePayments, 
    state: paymentState,
    nextPaymentDue
  } = usePayments()
  
  const { 
    data: renterData,
    hasActiveMaintenanceRequests,
    hasUnreadCommunications,
    urgentItems
  } = useRenterContext()
  
  const {
    activeRequests,
    pendingRequests,
    emergencyRequests
  } = useMaintenance()
  
  const {
    totalUnreadCount,
    hasUrgentCommunications,
    unreadNotifications,
    unreadMessages,
    urgentNotifications
  } = useCommunication()

  // Payment Badge Logic
  const paymentBadge = computed(() => {
    if (hasOverduePayments.value) {
      return {
        count: paymentState.upcoming_payments.filter(p => p.is_overdue).length,
        priority: 'urgent' as const,
        type: 'error' as const,
        pulsing: true
      }
    }
    
    if (hasDuePayments.value) {
      const dueSoonCount = paymentState.upcoming_payments.filter(p => 
        !p.is_overdue && p.days_until_due <= 7
      ).length
      
      return {
        count: dueSoonCount,
        priority: 'high' as const,
        type: 'warning' as const,
        pulsing: false
      }
    }
    
    // Show upcoming payments count
    const upcomingCount = paymentState.upcoming_payments.length
    if (upcomingCount > 0) {
      return {
        count: upcomingCount,
        priority: 'normal' as const,
        type: 'info' as const,
        pulsing: false
      }
    }
    
    return null
  })

  // Maintenance Badge Logic
  const maintenanceBadge = computed(() => {
    const emergency = emergencyRequests.value
    const active = activeRequests.value
    const pending = pendingRequests.value
    
    if (emergency.length > 0) {
      return {
        count: emergency.length,
        priority: 'urgent' as const,
        type: 'error' as const,
        pulsing: true
      }
    }
    
    if (active.length > 0) {
      return {
        count: active.length,
        priority: 'high' as const,
        type: 'warning' as const,
        pulsing: false
      }
    }
    
    if (pending.length > 0) {
      return {
        count: pending.length,
        priority: 'normal' as const,
        type: 'info' as const,
        pulsing: false
      }
    }
    
    return null
  })

  // Communication Badge Logic  
  const communicationBadge = computed(() => {
    const unreadTotal = totalUnreadCount.value
    const urgentCount = urgentNotifications.value.length
    
    if (urgentCount > 0) {
      return {
        count: urgentCount,
        priority: 'urgent' as const,
        type: 'error' as const,
        pulsing: true
      }
    }
    
    if (unreadTotal > 0) {
      const hasHighPriorityMessages = unreadNotifications.value.some(n => n.priority === 'high')
      
      return {
        count: unreadTotal,
        priority: hasHighPriorityMessages ? 'high' as const : 'normal' as const,
        type: hasHighPriorityMessages ? 'warning' as const : 'info' as const,
        pulsing: hasHighPriorityMessages
      }
    }
    
    return null
  })

  // Documents Badge Logic
  const documentsBadge = computed(() => {
    // TODO: Implement when document notifications are available
    // For now, return null (no badge)
    return null
  })

  // Lease Lifecycle Badge Logic
  const leaseBadge = computed(() => {
    const daysToRenewal = renterData.lease_context.days_to_renewal
    
    if (daysToRenewal >= 0 && daysToRenewal <= 30) {
      return {
        count: daysToRenewal,
        priority: 'urgent' as const,
        type: 'error' as const,
        pulsing: true,
        suffix: 'days'
      }
    }
    
    if (daysToRenewal >= 31 && daysToRenewal <= 60) {
      return {
        count: daysToRenewal,
        priority: 'high' as const,
        type: 'warning' as const,
        pulsing: false,
        suffix: 'days'
      }
    }
    
    if (daysToRenewal >= 61 && daysToRenewal <= 90) {
      return {
        count: daysToRenewal,
        priority: 'normal' as const,
        type: 'info' as const,
        pulsing: false,
        suffix: 'days'
      }
    }
    
    return null
  })

  // Emergency Badge Logic (always visible but contextual)
  const emergencyBadge = computed(() => {
    const emergencyCount = emergencyRequests.value.length
    
    if (emergencyCount > 0) {
      return {
        count: emergencyCount,
        priority: 'urgent' as const,
        type: 'error' as const,
        pulsing: true
      }
    }
    
    return null
  })

  // Overall urgency assessment
  const hasUrgentItems = computed(() => {
    return urgentItems.value.length > 0
  })

  const totalUrgentCount = computed(() => {
    return urgentItems.value.filter(item => item.priority === 'urgent').length
  })

  // Badge accessor by pillar
  const getBadgeForPillar = (pillarKey: string) => {
    switch (pillarKey) {
      case 'rentPayment':
        return paymentBadge.value
      case 'maintenanceSupport':
        return maintenanceBadge.value
      case 'communication':
        return communicationBadge.value
      case 'documentation':
        return documentsBadge.value
      case 'leaseLifecycle':
        return leaseBadge.value
      default:
        return null
    }
  }

  // Auto-expansion logic for navigation sections
  const shouldAutoExpand = (pillarKey: string) => {
    const badge = getBadgeForPillar(pillarKey)
    
    // Auto-expand if there are urgent or high priority items
    if (badge && (badge.priority === 'urgent' || badge.priority === 'high')) {
      return true
    }
    
    // Emergency section should expand if there are emergency requests
    if (pillarKey === 'emergency' && emergencyBadge.value) {
      return true
    }
    
    return false
  }

  return {
    // Individual badge data
    paymentBadge,
    maintenanceBadge,
    communicationBadge,
    documentsBadge,
    leaseBadge,
    emergencyBadge,
    
    // Overall state
    hasUrgentItems,
    totalUrgentCount,
    urgentItems,
    
    // Utility functions
    getBadgeForPillar,
    shouldAutoExpand
  }
}

// Type definitions for badges
export interface SmartBadge {
  count: number
  priority: 'urgent' | 'high' | 'normal'
  type: 'error' | 'warning' | 'info' | 'success'
  pulsing: boolean
  suffix?: string
}

export type BadgePriority = 'urgent' | 'high' | 'normal'
export type BadgeType = 'error' | 'warning' | 'info' | 'success'