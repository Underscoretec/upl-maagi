import { ref, reactive } from 'vue'
import { useTenantApiService } from './tenantApiService'

interface MetricUpdate {
  type: 'tenant_health' | 'system_performance' | 'user_activity' | 'tenant_status'
  data: any
  timestamp: number
}

interface TenantHealthUpdate {
  tenant_id: string
  health_score: number
  metrics: {
    performance: number
    resources: number
    user_activity: number
    security: number
    support: number
  }
}

interface SystemPerformanceUpdate {
  response_time: number
  uptime: number
  error_rate: number
  throughput: number
  user_satisfaction: number
  active_sessions: number
}

interface UserActivityUpdate {
  active_users: number
  new_logins: number
  tenant_switches: number
  api_calls: number
}

interface TenantStatusUpdate {
  tenant_id: string
  status: 'active' | 'inactive' | 'suspended' | 'onboarding' | 'trial'
  previous_status: string
  changed_at: string
}

class RealTimeMetricsService {
  private tenantApi = useTenantApiService()
  private updateInterval: NodeJS.Timeout | null = null
  private listeners: Map<string, Set<(update: MetricUpdate) => void>> = new Map()
  private isConnected = ref(false)
  private lastUpdate = ref<Date | null>(null)
  private connectionRetries = 0
  private maxRetries = 5

  // Reactive state for different metrics
  public tenantHealthMetrics = reactive<Map<string, TenantHealthUpdate>>(new Map())
  public systemPerformance = reactive<SystemPerformanceUpdate>({
    response_time: 0,
    uptime: 0,
    error_rate: 0,
    throughput: 0,
    user_satisfaction: 0,
    active_sessions: 0
  })
  public userActivity = reactive<UserActivityUpdate>({
    active_users: 0,
    new_logins: 0,
    tenant_switches: 0,
    api_calls: 0
  })

  /**
   * Start the real-time metrics service
   */
  connect() {
    if (this.isConnected.value) {
      return
    }

    console.log('🔌 Connecting to real-time metrics service...')
    this.isConnected.value = true
    this.connectionRetries = 0

    // Start periodic updates (simulating WebSocket connection)
    this.startPeriodicUpdates()

    // Initial data fetch
    this.fetchInitialData()
  }

  /**
   * Stop the real-time metrics service
   */
  disconnect() {
    if (!this.isConnected.value) {
      return
    }

    console.log('🔌 Disconnecting from real-time metrics service...')
    this.isConnected.value = false

    if (this.updateInterval) {
      clearInterval(this.updateInterval)
      this.updateInterval = null
    }
  }

  /**
   * Subscribe to specific metric updates
   */
  subscribe(metricType: string, callback: (update: MetricUpdate) => void) {
    if (!this.listeners.has(metricType)) {
      this.listeners.set(metricType, new Set())
    }
    this.listeners.get(metricType)!.add(callback)

    // Return unsubscribe function
    return () => {
      const callbacks = this.listeners.get(metricType)
      if (callbacks) {
        callbacks.delete(callback)
        if (callbacks.size === 0) {
          this.listeners.delete(metricType)
        }
      }
    }
  }

  /**
   * Get connection status
   */
  getConnectionStatus() {
    return {
      connected: this.isConnected.value,
      lastUpdate: this.lastUpdate.value,
      retries: this.connectionRetries
    }
  }

  /**
   * Get current system performance metrics
   */
  getSystemPerformance() {
    return this.systemPerformance
  }

  /**
   * Get current user activity metrics
   */
  getUserActivity() {
    return this.userActivity
  }

  /**
   * Get tenant health metrics for a specific tenant
   */
  getTenantHealth(tenantId: string): TenantHealthUpdate | null {
    return this.tenantHealthMetrics.get(tenantId) || null
  }

  /**
   * Get all tenant health metrics
   */
  getAllTenantHealth(): TenantHealthUpdate[] {
    return Array.from(this.tenantHealthMetrics.values())
  }

  private startPeriodicUpdates() {
    // Update every 5 seconds (simulating real-time updates)
    this.updateInterval = setInterval(() => {
      this.simulateMetricUpdates()
    }, 5000)
  }

  private async fetchInitialData() {
    try {
      // Initialize with mock data
      this.updateSystemPerformance({
        response_time: 142,
        uptime: 99.97,
        error_rate: 0.02,
        throughput: 1250,
        user_satisfaction: 4.8,
        active_sessions: 23
      })

      this.updateUserActivity({
        active_users: 247,
        new_logins: 12,
        tenant_switches: 3,
        api_calls: 15420
      })

      // Initialize tenant health for mock tenants
      const mockTenantHealth: TenantHealthUpdate[] = [
        {
          tenant_id: '1',
          health_score: 94,
          metrics: {
            performance: 95,
            resources: 88,
            user_activity: 92,
            security: 98,
            support: 90
          }
        },
        {
          tenant_id: '2',
          health_score: 87,
          metrics: {
            performance: 89,
            resources: 85,
            user_activity: 87,
            security: 95,
            support: 82
          }
        },
        {
          tenant_id: '3',
          health_score: 76,
          metrics: {
            performance: 78,
            resources: 72,
            user_activity: 75,
            security: 85,
            support: 70
          }
        },
        {
          tenant_id: '4',
          health_score: 45,
          metrics: {
            performance: 42,
            resources: 50,
            user_activity: 30,
            security: 75,
            support: 48
          }
        }
      ]

      mockTenantHealth.forEach(health => {
        this.tenantHealthMetrics.set(health.tenant_id, health)
      })

      this.lastUpdate.value = new Date()
      console.log('📊 Initial metrics data loaded')
    } catch (error) {
      console.error('Failed to fetch initial metrics data:', error)
      this.handleConnectionError()
    }
  }

  private simulateMetricUpdates() {
    try {
      // Simulate system performance updates
      this.updateSystemPerformance({
        response_time: this.addRandomVariation(this.systemPerformance.response_time, 10, 100, 300),
        uptime: this.addRandomVariation(this.systemPerformance.uptime, 0.1, 99.5, 100),
        error_rate: this.addRandomVariation(this.systemPerformance.error_rate, 0.01, 0, 1),
        throughput: this.addRandomVariation(this.systemPerformance.throughput, 100, 800, 2000),
        user_satisfaction: this.addRandomVariation(this.systemPerformance.user_satisfaction, 0.1, 4.0, 5.0),
        active_sessions: this.addRandomVariation(this.systemPerformance.active_sessions, 3, 10, 50)
      })

      // Simulate user activity updates
      this.updateUserActivity({
        active_users: this.addRandomVariation(this.userActivity.active_users, 5, 200, 300),
        new_logins: this.addRandomVariation(this.userActivity.new_logins, 2, 0, 20),
        tenant_switches: this.addRandomVariation(this.userActivity.tenant_switches, 1, 0, 10),
        api_calls: this.addRandomVariation(this.userActivity.api_calls, 500, 10000, 25000)
      })

      // Simulate tenant health updates
      this.tenantHealthMetrics.forEach((health, tenantId) => {
        const updatedHealth: TenantHealthUpdate = {
          ...health,
          metrics: {
            performance: this.addRandomVariation(health.metrics.performance, 2, 60, 100),
            resources: this.addRandomVariation(health.metrics.resources, 3, 50, 100),
            user_activity: this.addRandomVariation(health.metrics.user_activity, 4, 40, 100),
            security: this.addRandomVariation(health.metrics.security, 1, 80, 100),
            support: this.addRandomVariation(health.metrics.support, 3, 60, 100)
          }
        }

        // Calculate overall health score
        updatedHealth.health_score = Math.round(
          updatedHealth.metrics.performance * 0.4 +
          updatedHealth.metrics.resources * 0.25 +
          updatedHealth.metrics.user_activity * 0.2 +
          updatedHealth.metrics.security * 0.1 +
          updatedHealth.metrics.support * 0.05
        )

        this.tenantHealthMetrics.set(tenantId, updatedHealth)

        // Emit update event
        this.emitUpdate('tenant_health', updatedHealth)
      })

      // Simulate occasional tenant status changes (every ~30 seconds)
      if (Math.random() < 0.1) { // 10% chance each update cycle (5 seconds)
        this.simulateTenantStatusChange()
      }

      this.lastUpdate.value = new Date()
      this.connectionRetries = 0 // Reset retry counter on successful update

      console.log('📊 Metrics updated at', this.lastUpdate.value.toLocaleTimeString())
    } catch (error) {
      console.error('Failed to simulate metric updates:', error)
      this.handleConnectionError()
    }
  }

  private simulateTenantStatusChange() {
    // Simulate tenant status changes for real-time demo
    const tenantIds = ['1', '2', '3', '4']
    const statuses: Array<'active' | 'inactive' | 'suspended' | 'onboarding' | 'trial'> =
      ['active', 'inactive', 'suspended', 'onboarding', 'trial']

    const randomTenantId = tenantIds[Math.floor(Math.random() * tenantIds.length)]
    const currentStatus = 'active' // Assume current status, this would come from backend
    const newStatus = statuses[Math.floor(Math.random() * statuses.length)]

    // Only emit if status actually changed
    if (newStatus !== currentStatus) {
      const statusUpdate: TenantStatusUpdate = {
        tenant_id: randomTenantId,
        status: newStatus,
        previous_status: currentStatus,
        changed_at: new Date().toISOString()
      }

      console.log('🔄 Simulating tenant status change:', statusUpdate)
      this.emitUpdate('tenant_status', statusUpdate)
    }
  }

  private updateSystemPerformance(metrics: SystemPerformanceUpdate) {
    Object.assign(this.systemPerformance, metrics)
    this.emitUpdate('system_performance', metrics)
  }

  private updateUserActivity(activity: UserActivityUpdate) {
    Object.assign(this.userActivity, activity)
    this.emitUpdate('user_activity', activity)
  }

  private addRandomVariation(
    currentValue: number,
    maxVariation: number,
    minValue: number,
    maxValue: number
  ): number {
    const variation = (Math.random() - 0.5) * 2 * maxVariation
    const newValue = currentValue + variation
    return Math.max(minValue, Math.min(maxValue, newValue))
  }

  private emitUpdate(type: MetricUpdate['type'], data: any) {
    const update: MetricUpdate = {
      type,
      data,
      timestamp: Date.now()
    }

    // Notify all subscribers for this metric type
    const callbacks = this.listeners.get(type)
    if (callbacks) {
      callbacks.forEach(callback => {
        try {
          callback(update)
        } catch (error) {
          console.error(`Error in metric update callback for ${type}:`, error)
        }
      })
    }

    // Notify global listeners
    const globalCallbacks = this.listeners.get('*')
    if (globalCallbacks) {
      globalCallbacks.forEach(callback => {
        try {
          callback(update)
        } catch (error) {
          console.error('Error in global metric update callback:', error)
        }
      })
    }
  }

  private handleConnectionError() {
    this.connectionRetries++

    if (this.connectionRetries >= this.maxRetries) {
      console.error('🔌 Max connection retries reached, disconnecting...')
      this.disconnect()
      return
    }

    console.warn(`🔌 Connection error, retry ${this.connectionRetries}/${this.maxRetries}`)

    // Exponential backoff
    const retryDelay = Math.min(1000 * Math.pow(2, this.connectionRetries), 30000)
    setTimeout(() => {
      if (this.isConnected.value) {
        this.simulateMetricUpdates()
      }
    }, retryDelay)
  }
}

// Create singleton instance
const realTimeMetricsService = new RealTimeMetricsService()

// Composable for using the real-time metrics service
export function useRealTimeMetrics() {
  return {
    // Service methods
    connect: () => realTimeMetricsService.connect(),
    disconnect: () => realTimeMetricsService.disconnect(),
    subscribe: (type: string, callback: (update: MetricUpdate) => void) =>
      realTimeMetricsService.subscribe(type, callback),

    // Reactive state
    systemPerformance: realTimeMetricsService.getSystemPerformance(),
    userActivity: realTimeMetricsService.getUserActivity(),

    // Getter methods
    getConnectionStatus: () => realTimeMetricsService.getConnectionStatus(),
    getTenantHealth: (tenantId: string) => realTimeMetricsService.getTenantHealth(tenantId),
    getAllTenantHealth: () => realTimeMetricsService.getAllTenantHealth()
  }
}

export type { MetricUpdate, TenantHealthUpdate, SystemPerformanceUpdate, UserActivityUpdate }