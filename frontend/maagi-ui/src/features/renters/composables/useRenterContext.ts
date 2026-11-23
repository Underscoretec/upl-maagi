import { ref, computed, reactive, watch, onMounted, onUnmounted } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { apiClient } from '@/services/apiClient'
import { usePayments } from './usePayments'
import { useCommunication } from './useCommunication'

interface Property {
  id: string
  address: string
  unit?: string
  lease_end_date?: string
  lease_status?: 'active' | 'pending' | 'expired' | 'terminated'
  property_type?: string
  rent_amount?: number
}

interface PaymentStatus {
  is_overdue: boolean
  is_due_soon: boolean
  next_payment_amount?: number
  next_payment_date?: string
  overdue_amount?: number
  days_overdue?: number
}

interface MaintenanceStats {
  total_requests: number
  active_requests: number
  pending_requests: number
  completed_requests: number
  emergency_requests: number
}

interface CommunicationStats {
  unread_notifications: number
  unread_messages: number
  new_announcements: number
  total_unread: number
}

interface LeaseContext {
  days_to_renewal: number
  lease_expiry_date?: string
  renewal_options_available: boolean
  renewal_notice_required: boolean
  lease_status: 'active' | 'expiring' | 'expired' | 'pending_renewal'
}

interface RenterData {
  // User & Property Context
  user_properties: Property[]
  selected_property: Property | null
  
  // Payment Context
  payment_status: PaymentStatus
  
  // Maintenance Context
  maintenance_stats: MaintenanceStats
  
  // Communication Context
  communication_stats: CommunicationStats
  
  // Lease Context
  lease_context: LeaseContext
  
  // Meta
  last_updated: Date | null
  loading: boolean
  error: string | null
}

export function useRenterContext() {
  const authStore = useAuthStore()
  
  // Initialize payment composable
  const {
    hasOverduePayments,
    hasDuePayments,
    nextPaymentDue,
    state: paymentState
  } = usePayments()
  
  // Initialize communication composable
  const {
    totalUnreadCount,
    hasUrgentCommunications,
    state: communicationState
  } = useCommunication()
  
  // Reactive state
  const data = reactive<RenterData>({
    user_properties: [],
    selected_property: null,
    payment_status: {
      is_overdue: false,
      is_due_soon: false,
    },
    maintenance_stats: {
      total_requests: 0,
      active_requests: 0,
      pending_requests: 0,
      completed_requests: 0,
      emergency_requests: 0,
    },
    communication_stats: {
      unread_notifications: 0,
      unread_messages: 0,
      new_announcements: 0,
      total_unread: 0,
    },
    lease_context: {
      days_to_renewal: -1,
      renewal_options_available: false,
      renewal_notice_required: false,
      lease_status: 'active',
    },
    last_updated: null,
    loading: false,
    error: null,
  })
  
  // Polling interval reference
  let pollingInterval: number | null = null
  
  // Computed properties
  const hasMultipleProperties = computed(() => data.user_properties.length > 1)
  
  const hasOverduePayment = computed(() => hasOverduePayments.value)
  
  const hasActiveMaintenanceRequests = computed(() => data.maintenance_stats.active_requests > 0)
  
  const hasUnreadCommunications = computed(() => totalUnreadCount.value > 0)
  
  const needsLeaseRenewal = computed(() => {
    return data.lease_context.days_to_renewal >= 0 && data.lease_context.days_to_renewal <= 90
  })
  
  const urgentItems = computed(() => {
    const items = []
    
    if (hasOverduePayments.value) {
      const overdueAmount = paymentState.balance?.overdue_amount?.amount || 0
      items.push({
        type: 'payment',
        priority: 'urgent',
        message: overdueAmount > 0 ? `Payment overdue: $${overdueAmount}` : 'Payment overdue'
      })
    } else if (hasDuePayments.value && nextPaymentDue.value) {
      items.push({
        type: 'payment',
        priority: 'high',
        message: `Payment due ${nextPaymentDue.value.due_date}`
      })
    }
    
    if (data.maintenance_stats.emergency_requests > 0) {
      items.push({
        type: 'maintenance',
        priority: 'urgent',
        message: `${data.maintenance_stats.emergency_requests} emergency request(s)`
      })
    }
    
    if (hasUrgentCommunications.value) {
      items.push({
        type: 'communication',
        priority: 'urgent',
        message: `${totalUnreadCount.value} urgent communication(s)`
      })
    }
    
    if (data.lease_context.days_to_renewal >= 0 && data.lease_context.days_to_renewal <= 30) {
      items.push({
        type: 'lease',
        priority: 'high',
        message: `Lease renewal needed in ${data.lease_context.days_to_renewal} days`
      })
    }
    
    return items
  })
  
  // API Methods
  const fetchRenterData = async (propertyId?: string): Promise<void> => {
    if (!authStore.isAuthenticated) {
      data.error = 'User not authenticated'
      return
    }
    
    data.loading = true
    data.error = null
    
    try {
      // Fetch all data in parallel
      const [
        propertiesResponse,
        maintenanceResponse,
        // communicationResponse, // TODO: Implement when API is available
        // leaseResponse // TODO: Implement when API is available
      ] = await Promise.allSettled([
        fetchUserProperties(),
        fetchMaintenanceStats(propertyId),
        // fetchCommunicationStats(propertyId),
        // fetchLeaseContext(propertyId),
      ])
      
      // Process results
      if (propertiesResponse.status === 'fulfilled') {
        data.user_properties = propertiesResponse.value
        
        // Auto-select property if needed
        if (!data.selected_property && data.user_properties.length === 1) {
          data.selected_property = data.user_properties[0]
        } else if (propertyId) {
          data.selected_property = data.user_properties.find(p => p.id === propertyId) || null
        }
      }
      
      if (maintenanceResponse.status === 'fulfilled') {
        data.maintenance_stats = maintenanceResponse.value
      }
      
      // Update communication stats total
      data.communication_stats.total_unread = 
        data.communication_stats.unread_notifications + 
        data.communication_stats.unread_messages + 
        data.communication_stats.new_announcements
      
      data.last_updated = new Date()
      
    } catch (error) {
      console.error('Failed to fetch renter data:', error)
      data.error = error instanceof Error ? error.message : 'Unknown error occurred'
    } finally {
      data.loading = false
    }
  }
  
  const fetchUserProperties = async (): Promise<Property[]> => {
    try {
      // For now, we'll use the user's current property from auth store
      // TODO: Replace with actual properties API call when available
      const user = authStore.user
      if (!user) return []
      
      // Mock property data based on user context
      return [{
        id: 'property-1',
        address: user.email?.includes('demo') ? '123 Demo Street' : '456 Main Street',
        unit: 'Apt 101',
        lease_status: 'active',
        lease_end_date: '2025-12-31',
        property_type: 'apartment',
        rent_amount: 1500
      }]
    } catch (error) {
      console.error('Failed to fetch user properties:', error)
      return []
    }
  }
  
  
  const fetchMaintenanceStats = async (propertyId?: string): Promise<MaintenanceStats> => {
    try {
      // Use existing maintenance API with higher limit for accurate counts
      const response = await apiClient.get('/maintenance/requests?limit=100')

      // Parse paginated response structure: { data: { requests: [...], total: N } }
      const responseData = response.data
      let data = responseData?.data

      // If data is not in standard wrapper, try to use response.data directly
      if (!data && responseData && (responseData.requests || responseData.items || Array.isArray(responseData))) {
        data = responseData
      }

      // Extract requests array from different possible structures
      let requests: any[] = []
      if (Array.isArray(data?.requests)) {
        requests = data.requests
      } else if (Array.isArray(data?.items)) {
        requests = data.items
      } else if (Array.isArray(data?.data)) {
        requests = data.data
      } else if (Array.isArray(data)) {
        requests = data
      }

      // Backend MaintenanceRequestStatus enum values
      // Active = any non-terminal status
      const activeStatuses = ['submitted', 'reviewing', 'assessing', 'approved', 'assigned', 'scheduled', 'in_progress', 'on_hold', 'follow_up']
      // Pending = early workflow stages awaiting review/approval
      const pendingStatuses = ['submitted', 'reviewing', 'assessing']
      // Terminal = request finished
      const terminalStatuses = ['completed', 'cancelled', 'rejected']

      const stats = {
        total_requests: requests.length,
        active_requests: requests.filter((r: any) => activeStatuses.includes(r.status)).length,
        pending_requests: requests.filter((r: any) => pendingStatuses.includes(r.status)).length,
        completed_requests: requests.filter((r: any) => r.status === 'completed').length,
        emergency_requests: requests.filter((r: any) => r.urgency === 'emergency').length,
      }

      return stats
    } catch (error) {
      console.error('Failed to fetch maintenance stats:', error)
      return {
        total_requests: 0,
        active_requests: 0,
        pending_requests: 0,
        completed_requests: 0,
        emergency_requests: 0,
      }
    }
  }
  
  // Property management
  const selectProperty = async (property: Property | null): Promise<void> => {
    const previousProperty = data.selected_property
    data.selected_property = property
    
    // Refresh data for the new property
    if (property && property.id !== previousProperty?.id) {
      await fetchRenterData(property.id)
    }
  }
  
  // Auto-refresh functionality
  const startPolling = (intervalMs: number = 60000): void => {
    if (pollingInterval) {
      clearInterval(pollingInterval)
    }
    
    pollingInterval = window.setInterval(async () => {
      const propertyId = data.selected_property?.id
      await fetchRenterData(propertyId)
    }, intervalMs)
  }
  
  const stopPolling = (): void => {
    if (pollingInterval) {
      clearInterval(pollingInterval)
      pollingInterval = null
    }
  }
  
  // Manual refresh
  const refreshData = async (): Promise<void> => {
    const propertyId = data.selected_property?.id
    await fetchRenterData(propertyId)
  }
  
  // Watch for authentication changes
  watch(() => authStore.isAuthenticated, async (isAuthenticated) => {
    if (isAuthenticated) {
      await fetchRenterData()
      startPolling()
    } else {
      stopPolling()
      // Reset data
      Object.assign(data, {
        user_properties: [],
        selected_property: null,
        payment_status: { is_overdue: false, is_due_soon: false },
        maintenance_stats: {
          total_requests: 0,
          active_requests: 0,
          pending_requests: 0,
          completed_requests: 0,
          emergency_requests: 0,
        },
        communication_stats: {
          unread_notifications: 0,
          unread_messages: 0,
          new_announcements: 0,
          total_unread: 0,
        },
        lease_context: {
          days_to_renewal: -1,
          renewal_options_available: false,
          renewal_notice_required: false,
          lease_status: 'active' as const,
        },
        last_updated: null,
        loading: false,
        error: null,
      })
    }
  }, { immediate: true })
  
  // Lifecycle management
  onMounted(() => {
    if (authStore.isAuthenticated) {
      fetchRenterData()
      startPolling()
    }
  })
  
  onUnmounted(() => {
    stopPolling()
  })
  
  return {
    // Data
    data,
    
    // Computed properties
    hasMultipleProperties,
    hasOverduePayment,
    hasActiveMaintenanceRequests,
    hasUnreadCommunications,
    needsLeaseRenewal,
    urgentItems,
    
    // Methods
    fetchRenterData,
    selectProperty,
    refreshData,
    startPolling,
    stopPolling,
  }
}

// Type exports for external use
export type { RenterData, Property, PaymentStatus, MaintenanceStats, CommunicationStats, LeaseContext }