import { ref, computed, reactive, watch, nextTick } from 'vue'
import { useRoute } from 'vue-router'
import { useRenterContext, type RenterData } from './useRenterContext'

interface NavigationSection {
  id: string
  pillar: string
  expanded: boolean
  autoExpand: boolean
  priority: 'urgent' | 'high' | 'medium' | 'low'
  badge?: {
    content: string | number | null
    color: 'red' | 'yellow' | 'blue' | 'green' | 'purple' | 'orange' | 'gray'
    priority: 'urgent' | 'high' | 'medium' | 'low'
    pulsing: boolean
  }
}

interface NavigationState {
  sections: Record<string, NavigationSection>
  lastAutoExpansion: Date | null
  userInteracted: boolean
  mobileMenuOpen: boolean
}

export function useNavigationState() {
  const route = useRoute()
  const { data: renterData, hasOverduePayment, hasActiveMaintenanceRequests, hasUnreadCommunications, needsLeaseRenewal } = useRenterContext()
  
  // Navigation state
  const state = reactive<NavigationState>({
    sections: {
      payment: {
        id: 'payment',
        pillar: 'rent_payment',
        expanded: false,
        autoExpand: false,
        priority: 'medium',
      },
      maintenance: {
        id: 'maintenance',
        pillar: 'maintenance_support',
        expanded: false,
        autoExpand: false,
        priority: 'medium',
      },
      communication: {
        id: 'communication',
        pillar: 'notification_communication',
        expanded: false,
        autoExpand: false,
        priority: 'medium',
      },
      documents: {
        id: 'documents',
        pillar: 'documentation_archiving',
        expanded: false,
        autoExpand: false,
        priority: 'medium',
      },
      lifecycle: {
        id: 'lifecycle',
        pillar: 'lease_lifecycle',
        expanded: false,
        autoExpand: false,
        priority: 'medium',
      },
      properties: {
        id: 'properties',
        pillar: 'multi_property',
        expanded: false,
        autoExpand: false,
        priority: 'medium',
      },
    },
    lastAutoExpansion: null,
    userInteracted: false,
    mobileMenuOpen: false,
  })
  
  // User preferences (could be stored in localStorage)
  const userPreferences = ref({
    disableAutoExpansion: false,
    collapsedSections: [] as string[],
    preferredExpansionMode: 'smart' as 'smart' | 'manual' | 'all',
  })
  
  // Auto-expansion rules
  const autoExpansionRules = computed(() => ({
    payment: hasOverduePayment.value || renterData.payment_status.is_due_soon,
    maintenance: hasActiveMaintenanceRequests.value || renterData.maintenance_stats.emergency_requests > 0,
    communication: hasUnreadCommunications.value || renterData.communication_stats.unread_notifications > 5,
    lifecycle: needsLeaseRenewal.value,
    documents: false, // Manual expansion only
    properties: renterData.user_properties.length > 1, // Multi-property scenario
  }))
  
  // Badge computation
  const computeBadges = computed(() => ({
    payment: computePaymentBadge(),
    maintenance: computeMaintenanceBadge(),
    communication: computeCommunicationBadge(),
    documents: null, // No badge needed
    lifecycle: computeLeaseRenewalBadge(),
    properties: null, // No badge needed
  }))
  
  // Route-based expansion
  const routeBasedExpansion = computed(() => {
    const routePath = route.path
    const routeName = route.name as string
    
    if (routePath.includes('/payments') || routeName?.includes('payment')) {
      return 'payment'
    }
    if (routePath.includes('/maintenance') || routeName?.includes('maintenance')) {
      return 'maintenance'
    }
    if (routePath.includes('/messages') || routePath.includes('/notifications') || routeName?.includes('communication')) {
      return 'communication'
    }
    if (routePath.includes('/documents') || routeName?.includes('document')) {
      return 'documents'
    }
    if (routePath.includes('/lease') || routeName?.includes('lease') || routeName?.includes('renewal')) {
      return 'lifecycle'
    }
    
    return null
  })
  
  // Badge computation methods
  function computePaymentBadge() {
    if (hasOverduePayment.value) {
      return {
        content: 'OVERDUE',
        color: 'red' as const,
        priority: 'urgent' as const,
        pulsing: true,
      }
    }
    if (renterData.payment_status.is_due_soon) {
      return {
        content: 'DUE',
        color: 'yellow' as const,
        priority: 'high' as const,
        pulsing: false,
      }
    }
    return null
  }
  
  function computeMaintenanceBadge() {
    const { active_requests, emergency_requests } = renterData.maintenance_stats
    
    if (emergency_requests > 0) {
      return {
        content: emergency_requests,
        color: 'red' as const,
        priority: 'urgent' as const,
        pulsing: true,
      }
    }
    if (active_requests > 0) {
      return {
        content: active_requests,
        color: 'blue' as const,
        priority: 'medium' as const,
        pulsing: false,
      }
    }
    return null
  }
  
  function computeCommunicationBadge() {
    const { total_unread } = renterData.communication_stats
    
    if (total_unread > 10) {
      return {
        content: total_unread,
        color: 'red' as const,
        priority: 'high' as const,
        pulsing: false,
      }
    }
    if (total_unread > 0) {
      return {
        content: total_unread,
        color: 'blue' as const,
        priority: 'medium' as const,
        pulsing: false,
      }
    }
    return null
  }
  
  function computeLeaseRenewalBadge() {
    const { days_to_renewal, renewal_options_available } = renterData.lease_context
    
    if (days_to_renewal >= 0 && days_to_renewal <= 30 && renewal_options_available) {
      return {
        content: 'SOON',
        color: 'orange' as const,
        priority: 'high' as const,
        pulsing: false,
      }
    }
    if (days_to_renewal >= 0 && days_to_renewal <= 90 && renewal_options_available) {
      return {
        content: 'REVIEW',
        color: 'yellow' as const,
        priority: 'medium' as const,
        pulsing: false,
      }
    }
    return null
  }
  
  // Section management methods
  const toggleSection = (sectionId: string): void => {
    if (!state.sections[sectionId]) return
    
    const section = state.sections[sectionId]
    section.expanded = !section.expanded
    state.userInteracted = true
    
    // Store user preference
    if (section.expanded) {
      userPreferences.value.collapsedSections = userPreferences.value.collapsedSections.filter(id => id !== sectionId)
    } else {
      userPreferences.value.collapsedSections.push(sectionId)
    }
    
    saveUserPreferences()
  }
  
  const expandSection = (sectionId: string, source: 'user' | 'auto' | 'route' = 'user'): void => {
    if (!state.sections[sectionId]) return
    
    state.sections[sectionId].expanded = true
    
    if (source === 'user') {
      state.userInteracted = true
      userPreferences.value.collapsedSections = userPreferences.value.collapsedSections.filter(id => id !== sectionId)
      saveUserPreferences()
    }
  }
  
  const collapseSection = (sectionId: string, source: 'user' | 'auto' = 'user'): void => {
    if (!state.sections[sectionId]) return
    
    state.sections[sectionId].expanded = false
    
    if (source === 'user') {
      state.userInteracted = true
      if (!userPreferences.value.collapsedSections.includes(sectionId)) {
        userPreferences.value.collapsedSections.push(sectionId)
      }
      saveUserPreferences()
    }
  }
  
  const collapseAll = (): void => {
    Object.keys(state.sections).forEach(sectionId => {
      collapseSection(sectionId, 'user')
    })
  }
  
  const expandAll = (): void => {
    Object.keys(state.sections).forEach(sectionId => {
      expandSection(sectionId, 'user')
    })
  }
  
  // Auto-expansion logic
  const applyAutoExpansion = async (): Promise<void> => {
    if (userPreferences.value.disableAutoExpansion || userPreferences.value.preferredExpansionMode === 'manual') {
      return
    }
    
    await nextTick()
    
    Object.entries(autoExpansionRules.value).forEach(([sectionId, shouldExpand]) => {
      const section = state.sections[sectionId]
      if (!section) return
      
      const isUserCollapsed = userPreferences.value.collapsedSections.includes(sectionId)
      
      if (shouldExpand && !isUserCollapsed) {
        section.autoExpand = true
        section.expanded = true
      } else if (!shouldExpand && section.autoExpand) {
        section.autoExpand = false
        section.expanded = false
      }
    })
    
    state.lastAutoExpansion = new Date()
  }
  
  // Route-based expansion
  const applyRouteBasedExpansion = async (): Promise<void> => {
    const targetSection = routeBasedExpansion.value
    if (!targetSection) return
    
    await nextTick()
    expandSection(targetSection, 'route')
  }
  
  // Update badges and priorities
  const updateSectionStates = (): void => {
    Object.entries(computeBadges.value).forEach(([sectionId, badge]) => {
      const section = state.sections[sectionId]
      if (!section) return
      
      section.badge = badge
      
      // Update priority based on badge
      if (badge?.priority) {
        section.priority = badge.priority
      } else if (autoExpansionRules.value[sectionId as keyof typeof autoExpansionRules.value]) {
        section.priority = 'high'
      } else {
        section.priority = 'medium'
      }
    })
  }
  
  // Mobile menu management
  const toggleMobileMenu = (): void => {
    state.mobileMenuOpen = !state.mobileMenuOpen
  }
  
  const closeMobileMenu = (): void => {
    state.mobileMenuOpen = false
  }
  
  // User preferences management
  const saveUserPreferences = (): void => {
    try {
      localStorage.setItem('renter-navigation-preferences', JSON.stringify(userPreferences.value))
    } catch (error) {
      console.warn('Failed to save navigation preferences:', error)
    }
  }
  
  const loadUserPreferences = (): void => {
    try {
      const saved = localStorage.getItem('renter-navigation-preferences')
      if (saved) {
        const parsed = JSON.parse(saved)
        userPreferences.value = { ...userPreferences.value, ...parsed }
        
        // Apply saved collapsed state
        userPreferences.value.collapsedSections.forEach(sectionId => {
          if (state.sections[sectionId]) {
            state.sections[sectionId].expanded = false
          }
        })
      }
    } catch (error) {
      console.warn('Failed to load navigation preferences:', error)
    }
  }
  
  // Computed properties for external use
  const expandedSections = computed(() => 
    Object.values(state.sections).filter(section => section.expanded)
  )
  
  const urgentSections = computed(() =>
    Object.values(state.sections).filter(section => section.priority === 'urgent')
  )
  
  const hasUrgentItems = computed(() => urgentSections.value.length > 0)
  
  // Watchers
  watch(() => renterData, () => {
    updateSectionStates()
    applyAutoExpansion()
  }, { deep: true })
  
  watch(() => routeBasedExpansion.value, () => {
    applyRouteBasedExpansion()
  })
  
  // Initialize
  loadUserPreferences()
  updateSectionStates()
  applyAutoExpansion()
  applyRouteBasedExpansion()
  
  return {
    // State
    state,
    userPreferences,
    
    // Computed
    autoExpansionRules,
    computeBadges,
    routeBasedExpansion,
    expandedSections,
    urgentSections,
    hasUrgentItems,
    
    // Section management
    toggleSection,
    expandSection,
    collapseSection,
    collapseAll,
    expandAll,
    
    // Auto behavior
    applyAutoExpansion,
    applyRouteBasedExpansion,
    updateSectionStates,
    
    // Mobile
    toggleMobileMenu,
    closeMobileMenu,
    
    // Preferences
    saveUserPreferences,
    loadUserPreferences,
  }
}

// Type exports
export type { NavigationSection, NavigationState }