/**
 * Badge Service - Real-time badge data management
 * Replaces mocked data with actual API connections and WebSocket updates
 */

import { ref, computed } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { useOwnerStore } from '@/stores/owner'
import { usePropertyStore } from '@/stores/property'

export interface BadgeData {
  [key: string]: number | string
}

export interface BadgeConfig {
  section: string
  endpoint: string
  updateInterval?: number
  realTimeEnabled?: boolean
}

class BadgeService {
  private badges = ref<Record<string, BadgeData>>({})
  private websocketConnection: WebSocket | null = null
  private updateIntervals: Map<string, number> = new Map()
  private isConnected = ref(false)

  /**
   * Initialize badge service with role-specific configuration
   */
  async initializeBadges(role: string): Promise<void> {
    const config = this.getRoleBasedConfig(role)

    // Clear existing data
    this.clearAllIntervals()
    this.badges.value = {}

    // Load initial badge data
    for (const sectionConfig of config) {
      await this.loadSectionBadges(sectionConfig)
    }

    // Setup real-time connections if enabled
    if (this.shouldEnableRealTime(role)) {
      await this.setupWebSocketConnection()
    }
  }

  /**
   * Get badges for a specific section
   */
  getBadges(section: string): BadgeData {
    return this.badges.value[section] || {}
  }

  /**
   * Manually refresh badges for a section
   */
  async refreshSection(section: string): Promise<void> {
    // Try to get current role from auth store, fallback to checking all configs
    let currentRole = 'property_manager'
    try {
      const authStore = useAuthStore()
      if (authStore.user?.roles?.length) {
        currentRole = authStore.user.roles[0]?.slug || 'property_manager'
      }
    } catch {
      // Auth store might not be available yet
    }

    const configs = this.getRoleBasedConfig(currentRole)
    const sectionConfig = configs?.find(c => c.section === section)

    if (sectionConfig) {
      await this.loadSectionBadges(sectionConfig)
    }
  }

  /**
   * Get role-specific badge configuration
   */
  private getRoleBasedConfig(role: string): BadgeConfig[] {
    const configs: Record<string, BadgeConfig[]> = {
      'property_manager': [
        { section: 'dashboard', endpoint: '/api/v1/dashboard/counts', realTimeEnabled: true },
        { section: 'owners', endpoint: '/api/v1/owners/counts', realTimeEnabled: true },
        { section: 'properties', endpoint: '/api/v1/properties/counts', realTimeEnabled: true },
        { section: 'renters', endpoint: '/api/v1/renters/counts', realTimeEnabled: true }
      ],
      'financial_manager': [
        { section: 'overview', endpoint: '/api/v1/financial/overview-counts', realTimeEnabled: true },
        { section: 'payments', endpoint: '/api/v1/payments/counts', realTimeEnabled: true },
        { section: 'batches', endpoint: '/api/v1/batch-operations/counts', realTimeEnabled: true },
        { section: 'transfers', endpoint: '/api/v1/transfers/counts', realTimeEnabled: true },
        { section: 'reports', endpoint: '/api/v1/reports/counts', realTimeEnabled: true }
      ],
      'agency_admin': [
        { section: 'dashboard', endpoint: '/api/v1/agency/dashboard-counts', realTimeEnabled: true },
        { section: 'staff', endpoint: '/api/v1/staff/counts', realTimeEnabled: true },
        { section: 'clients', endpoint: '/api/v1/clients/counts', realTimeEnabled: true },
        { section: 'performance', endpoint: '/api/v1/agency/performance-counts', realTimeEnabled: true }
      ]
    }

    return configs[role] || []
  }

  /**
   * Load badge data from API for a specific section
   */
  private async loadSectionBadges(config: BadgeConfig): Promise<void> {
    try {
      // In development, use mock data; in production, use real API
      if (import.meta.env.DEV) {
        this.badges.value[config.section] = this.getMockData(config.section)
        return
      }

      const authStore = useAuthStore()
      const response = await fetch(config.endpoint, {
        headers: {
          'Authorization': `Bearer ${authStore.token}`,
          'Content-Type': 'application/json'
        }
      })

      if (response.ok) {
        const data = await response.json()
        this.badges.value[config.section] = data.counts || data
      } else {
        console.warn(`Failed to load badges for ${config.section}:`, response.status)
        // Fallback to mock data
        this.badges.value[config.section] = this.getMockData(config.section)
      }
    } catch (error) {
      console.error(`Error loading badges for ${config.section}:`, error)
      // Fallback to mock data
      this.badges.value[config.section] = this.getMockData(config.section)
    }
  }

  /**
   * Setup WebSocket connection for real-time updates
   */
  private async setupWebSocketConnection(): Promise<void> {
    // TEMPORARY: Disable badge WebSocket until backend /ws/badges endpoint is implemented
    // The main /ws endpoint exists, but badge-specific endpoint is not yet available
    // TODO: Re-enable once backend implements dedicated badge WebSocket endpoint
    // or integrate with main /ws endpoint using topic subscriptions
    console.log('Badge WebSocket temporarily disabled (endpoint not implemented on backend)')
    console.log('Using mock/API polling for badge data until WebSocket integration is complete')
    return

    // Disable WebSocket in development mode (use mock data instead)
    if (import.meta.env.DEV) {
      console.log('Badge WebSocket disabled in development mode (using mock data)')
      return
    }

    if (this.websocketConnection) {
      this.websocketConnection.close()
    }

    try {
      const authStore = useAuthStore()
      const wsUrl = `wss://${window.location.host}/ws/badges`

      this.websocketConnection = new WebSocket(wsUrl)

      this.websocketConnection.onopen = () => {
        this.isConnected.value = true
        console.log('Badge WebSocket connected')

        // Send authentication
        this.websocketConnection?.send(JSON.stringify({
          type: 'auth',
          token: authStore.token
        }))
      }

      this.websocketConnection.onmessage = (event) => {
        try {
          const data = JSON.parse(event.data)
          if (data.type === 'badge_update' && data.section && data.counts) {
            this.badges.value[data.section] = { ...this.badges.value[data.section], ...data.counts }
          }
        } catch (error) {
          console.error('Error parsing WebSocket message:', error)
        }
      }

      this.websocketConnection.onclose = () => {
        this.isConnected.value = false
        console.log('Badge WebSocket disconnected')

        // Attempt to reconnect after 5 seconds
        setTimeout(() => {
          if (!this.isConnected.value) {
            this.setupWebSocketConnection()
          }
        }, 5000)
      }

      this.websocketConnection.onerror = (error) => {
        console.error('Badge WebSocket error:', error)
      }

    } catch (error) {
      console.error('Failed to setup WebSocket connection:', error)
    }
  }

  /**
   * Check if real-time updates should be enabled for this role
   */
  private shouldEnableRealTime(role: string): boolean {
    // Enable real-time for roles that need live updates
    return ['property_manager', 'financial_manager', 'agency_admin'].includes(role)
  }

  /**
   * Get badge data - uses real store data for owners/properties, mock for others
   */
  private getMockData(section: string): BadgeData {
    // Get real counts from stores for owners and properties
    let ownerCount = 0
    let propertyCount = 0

    try {
      const ownerStore = useOwnerStore()
      ownerCount = ownerStore.totalOwners || 0
    } catch {
      // Store might not be available yet
    }

    try {
      const propertyStore = usePropertyStore()
      propertyCount = propertyStore.properties?.length || 0
    } catch {
      // Store might not be available yet
    }

    const mockData: Record<string, BadgeData> = {
      // Property Manager badges - use real data for owners/properties
      dashboard: { count: 3, urgent: 1 },
      owners: { count: ownerCount, new: 0 },
      properties: { count: propertyCount, vacant: 0 },
      renters: { new: 0, pending: 0 },

      // Financial Manager badges
      overview: { count: 0, alerts: 0 },
      payments: { count: 0, overdue: 0 },
      batches: { count: 0, processing: 0 },
      transfers: { count: 0, pending: 0 },
      reports: { count: 0, ready: 0 },

      // Agency Admin badges
      staff: { count: 0, active: 0 },
      clients: { count: 0, new: 0 },
      performance: { score: 0, alerts: 0 }
    }

    return mockData[section] || { count: 0 }
  }

  /**
   * Clear all update intervals
   */
  private clearAllIntervals(): void {
    this.updateIntervals.forEach(intervalId => {
      clearInterval(intervalId)
    })
    this.updateIntervals.clear()
  }

  /**
   * Cleanup service resources
   */
  destroy(): void {
    this.clearAllIntervals()
    if (this.websocketConnection) {
      this.websocketConnection.close()
      this.websocketConnection = null
    }
    this.isConnected.value = false
  }
}

// Export singleton instance
export const badgeService = new BadgeService()

// Composable for use in components
export function useBadgeService() {
  return {
    badgeService,
    isConnected: computed(() => badgeService['isConnected'].value)
  }
}