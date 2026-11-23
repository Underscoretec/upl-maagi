/**
 * Schedule Definition API Service
 * Handles communication with schedule definition endpoints (NOT tenant-isolated)
 *
 * Schedule definitions are global templates available to all tenants.
 * Think of them as a "catalog" or "menu" of available schedule types.
 */

import { createApiClient, handleApiResponse } from '../apiClient'
import type { AxiosInstance } from 'axios'
import type { ApiResponse } from '@/types/api'
import type {
  ScheduleDefinition,
  ListScheduleDefinitionsResponse,
  ScheduleCategory,
} from '@/types/scheduling/schedule.types'

class ScheduleDefinitionService {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient({
      timeout: 15000, // 15 second timeout
    })
  }

  /**
   * List all available schedule definitions
   *
   * @param category - Optional filter by schedule category
   * @param activeOnly - Only return active definitions
   * @returns List of schedule definitions with total count
   */
  async listDefinitions(
    category?: ScheduleCategory,
    activeOnly: boolean = true
  ): Promise<ListScheduleDefinitionsResponse> {
    try {
      const params = new URLSearchParams()

      if (category) {
        params.append('category', category)
      }

      if (activeOnly) {
        params.append('active_only', 'true')
      }

      const queryString = params.toString()
      const url = `/schedules/definitions${queryString ? `?${queryString}` : ''}`

      const response = await this.client.get<ApiResponse<ListScheduleDefinitionsResponse>>(url)

      return handleApiResponse(response)
    } catch (error: any) {
      console.error('Failed to fetch schedule definitions:', error)
      throw error
    }
  }

  /**
   * Get a specific schedule definition by type
   *
   * @param scheduleType - The schedule type identifier (e.g., 'rent_reminder', 'lease_expiry_notice')
   * @returns Schedule definition details
   */
  async getDefinition(scheduleType: string): Promise<ScheduleDefinition> {
    try {
      const response = await this.client.get<ApiResponse<ScheduleDefinition>>(
        `/schedules/definitions/${scheduleType}`
      )

      return handleApiResponse(response)
    } catch (error: any) {
      console.error(`Failed to fetch schedule definition: ${scheduleType}`, error)
      throw error
    }
  }

  /**
   * Get definitions by category
   * Helper method that wraps listDefinitions with category filter
   *
   * @param category - Schedule category to filter by
   * @returns List of schedule definitions in that category
   */
  async getDefinitionsByCategory(category: ScheduleCategory): Promise<ScheduleDefinition[]> {
    const response = await this.listDefinitions(category, true)
    return response.definitions
  }

  /**
   * Get all notification schedule definitions
   * Convenience method for notification category
   */
  async getNotificationDefinitions(): Promise<ScheduleDefinition[]> {
    return this.getDefinitionsByCategory('notification' as ScheduleCategory)
  }

  /**
   * Get all financial schedule definitions
   * Convenience method for financial category
   */
  async getFinancialDefinitions(): Promise<ScheduleDefinition[]> {
    return this.getDefinitionsByCategory('financial' as ScheduleCategory)
  }

  /**
   * Get all reporting schedule definitions
   * Convenience method for reporting category
   */
  async getReportingDefinitions(): Promise<ScheduleDefinition[]> {
    return this.getDefinitionsByCategory('reporting' as ScheduleCategory)
  }
}

// Export singleton instance
export const scheduleDefinitionService = new ScheduleDefinitionService()
