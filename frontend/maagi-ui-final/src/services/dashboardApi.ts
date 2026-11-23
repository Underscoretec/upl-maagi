import type { AxiosInstance } from 'axios'
import { apiClient, on403Return } from './apiClient'
import { useAuthStore } from '@/stores/auth'

export interface DashboardKPI {
  propertyOwners: number
  managedProperties: number
  rentedProperties: number
  availableProperties: number
  maintenanceRequests: number
  prospects: number
  /** Total leases (for agency admin dashboard) */
  activeLeases: number
  /** Set when the API returned 403 for that domain (so UI can avoid "add first" prompts). */
  deniedOwners?: boolean
  deniedProperties?: boolean
  deniedLeases?: boolean
}

function is403(error: unknown): boolean {
  const err = error as { response?: { status?: number } }
  return err?.response?.status === 403
}

class DashboardApiService {
  private client: AxiosInstance

  constructor() {
    this.client = apiClient
  }

  async getKPIs(): Promise<DashboardKPI> {
    try {
      // Fetch owners, properties, leases with 403 flags so onboarding can rely on actual 403, not permission names.
      const [ownersResult, propertiesResult, leasesResult, rentedProperties, availableProperties, maintenance, prospects] =
        await Promise.all([
          this.getPropertyOwnersCountWith403(),
          this.getManagedPropertiesCountWith403(),
          this.getLeasesCountWith403(),
          this.getRentedPropertiesCount(),
          this.getAvailablePropertiesCount(),
          this.getMaintenanceRequestsCount(),
          this.getProspectsCount(),
        ])

      return {
        propertyOwners: ownersResult.value,
        managedProperties: propertiesResult.value,
        rentedProperties,
        availableProperties,
        maintenanceRequests: maintenance,
        prospects,
        activeLeases: leasesResult.value,
        deniedOwners: ownersResult.denied,
        deniedProperties: propertiesResult.denied,
        deniedLeases: leasesResult.denied,
      }
    } catch (error: unknown) {
      console.error('Failed to fetch KPIs:', error instanceof Error ? error.message : error)
      return {
        propertyOwners: 0,
        managedProperties: 0,
        rentedProperties: 0,
        availableProperties: 0,
        maintenanceRequests: 0,
        prospects: 0,
        activeLeases: 0,
      }
    }
  }

  private async getPropertyOwnersCountWith403(): Promise<{ value: number; denied: boolean }> {
    try {
      const { ownerApi } = await import('./ownerApi')
      const value = await ownerApi.getOwnersCount()
      return { value, denied: false }
    } catch (error: unknown) {
      if (is403(error)) {
        useAuthStore().record403Permission('owners:read')
        return { value: 0, denied: true }
      }
      console.error(
        'Failed to fetch property owners count:',
        error instanceof Error ? error.message : error,
      )
      return { value: 0, denied: false }
    }
  }

  private async getManagedPropertiesCountWith403(): Promise<{ value: number; denied: boolean }> {
    try {
      const { propertyApi } = await import('./propertyApi')
      const value = await propertyApi.getPropertiesCount()
      return { value, denied: false }
    } catch (error: unknown) {
      if (is403(error)) {
        useAuthStore().record403Permission('properties:read')
        return { value: 0, denied: true }
      }
      console.error(
        'Failed to fetch managed properties count:',
        error instanceof Error ? error.message : error,
      )
      return { value: 0, denied: false }
    }
  }

  private async getLeasesCountWith403(): Promise<{ value: number; denied: boolean }> {
    try {
      const { leaseApi } = await import('./leaseApi')
      const { total } = await leaseApi.listLeases({ page: 1, page_size: 1 })
      return { value: total ?? 0, denied: false }
    } catch (error: unknown) {
      if (is403(error)) {
        useAuthStore().record403Permission('leases:read')
        return { value: 0, denied: true }
      }
      console.error(
        'Failed to fetch leases count:',
        error instanceof Error ? error.message : error,
      )
      return { value: 0, denied: false }
    }
  }

  async getRentedPropertiesCount(): Promise<number> {
    try {
      const { propertyApi } = await import('./propertyApi')
      const response = await propertyApi.getProperties({
        status: 'rented',
        page_size: 1,
      })
      return response.data.total || 0
    } catch (error: unknown) {
      try {
        return on403Return(error, 'properties:read', 0)
      } catch {
        const err = error as { response?: { status?: number; data?: { details?: string } } }
        if (err?.response?.status === 500 && err?.response?.data?.details?.includes('enum')) {
          console.warn('Backend enum error for rented status, returning 0')
          return 0
        }
        console.error(
          'Failed to fetch rented properties count:',
          error instanceof Error ? error.message : error,
        )
        return 0
      }
    }
  }

  async getAvailablePropertiesCount(): Promise<number> {
    try {
      const { propertyApi } = await import('./propertyApi')
      const response = await propertyApi.getProperties({
        status: 'available',
        page_size: 1,
      })
      return response.data.total || 0
    } catch (error: unknown) {
      try {
        return on403Return(error, 'properties:read', 0)
      } catch {
        const err = error as { response?: { status?: number; data?: { details?: string } } }
        if (err?.response?.status === 500 && err?.response?.data?.details?.includes('enum')) {
          console.warn('Backend enum error for available status, returning 0')
          return 0
        }
        console.error(
          'Failed to fetch available properties count:',
          error instanceof Error ? error.message : error,
        )
        return 0
      }
    }
  }

  async getMaintenanceRequestsCount(): Promise<number> {
    try {
      const { maintenanceApi } = await import('./maintenanceApi')
      const response = await maintenanceApi.listRequests({
        page: 1,
        page_size: 1,
      })
      return response.total || 0
    } catch (error: unknown) {
      try {
        return on403Return(error, 'maintenance:read', 0)
      } catch {
        const err = error as { response?: { status?: number } }
        if (err?.response?.status === 404) {
          console.warn(
            '⚠️ Maintenance requests endpoint not implemented yet (404). Showing 0 as placeholder.',
          )
        } else {
          console.error(
            'Failed to fetch maintenance requests count:',
            error instanceof Error ? error.message : error,
          )
        }
        return 0
      }
    }
  }

  async getProspectsCount(): Promise<number> {
    try {
      const { prospectApi } = await import('./prospectApi')
      const response = await prospectApi.getProspects({
        page_size: 1,
      })
      return response.data.total || 0
    } catch (error: unknown) {
      try {
        return on403Return(error, 'prospects:read', 0)
      } catch {
        console.error(
          'Failed to fetch prospects count:',
          error instanceof Error ? error.message : error,
        )
        return 0
      }
    }
  }
}

export const dashboardApi = new DashboardApiService()
