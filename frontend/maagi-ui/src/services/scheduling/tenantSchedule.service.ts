/**
 * Tenant Schedule API Service
 * Handles communication with tenant schedule endpoints (TENANT-ISOLATED)
 *
 * Tenant schedules are schedule instances created from definitions.
 * Each schedule is tenant-specific and includes custom configuration.
 */

import { createApiClient, handleApiResponse, buildQueryParams } from '../apiClient'
import type { AxiosInstance } from 'axios'
import type { ApiResponse } from '@/types/api'
import type {
  TenantSchedule,
  CreateScheduleRequest,
  UpdateScheduleRequest,
  ListSchedulesResponse,
  ScheduleListFilter,
  ExecutionHistoryResponse,
  ExecutionHistoryFilter,
  ExecutionStatistics,
  UpcomingSchedulesResponse,
  TestNotificationRequest,
  TestNotificationResponse,
  ScheduleActionResult,
  CalendarEvent,
  CalendarEventsResponse,
} from '@/types/scheduling/schedule.types'

class TenantScheduleService {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient({
      timeout: 30000, // 30 second timeout for operations that may take longer
    })
  }

  /**
   * Create a new schedule instance for the tenant
   *
   * @param request - Schedule creation parameters
   * @returns Created schedule
   */
  async createSchedule(request: CreateScheduleRequest): Promise<TenantSchedule> {
    try {
      const response = await this.client.post<ApiResponse<TenantSchedule>>(
        '/schedules',
        request
      )

      return handleApiResponse(response)
    } catch (error: any) {
      console.error('Failed to create schedule:', error)
      throw error
    }
  }

  /**
   * List all schedules for the current tenant
   *
   * @param filter - Optional filters for the schedule list
   * @returns Paginated list of schedules
   */
  async listSchedules(filter?: ScheduleListFilter): Promise<ListSchedulesResponse> {
    try {
      const params = buildQueryParams(filter || {})
      const queryString = params.toString()
      const url = `/schedules${queryString ? `?${queryString}` : ''}`

      const response = await this.client.get<ApiResponse<ListSchedulesResponse>>(url)

      return handleApiResponse(response)
    } catch (error: any) {
      console.error('Failed to fetch schedules:', error)
      throw error
    }
  }

  /**
   * Get a specific schedule by ID
   *
   * @param id - Schedule ID
   * @returns Schedule details
   */
  async getSchedule(id: string): Promise<TenantSchedule> {
    try {
      const response = await this.client.get<ApiResponse<TenantSchedule>>(
        `/schedules/${id}`
      )

      return handleApiResponse(response)
    } catch (error: any) {
      console.error(`Failed to fetch schedule: ${id}`, error)
      throw error
    }
  }

  /**
   * Update an existing schedule
   *
   * @param id - Schedule ID
   * @param request - Schedule update parameters
   * @returns Updated schedule
   */
  async updateSchedule(id: string, request: UpdateScheduleRequest): Promise<TenantSchedule> {
    try {
      const response = await this.client.put<ApiResponse<TenantSchedule>>(
        `/schedules/${id}`,
        request
      )

      return handleApiResponse(response)
    } catch (error: any) {
      console.error(`Failed to update schedule: ${id}`, error)
      throw error
    }
  }

  /**
   * Delete a schedule
   *
   * @param id - Schedule ID
   */
  async deleteSchedule(id: string): Promise<void> {
    try {
      const response = await this.client.delete<ApiResponse<void>>(`/schedules/${id}`)

      handleApiResponse(response)
    } catch (error: any) {
      console.error(`Failed to delete schedule: ${id}`, error)
      throw error
    }
  }

  /**
   * Pause a schedule
   * Temporarily stops schedule execution without deleting it
   *
   * @param id - Schedule ID
   * @returns Updated schedule with paused status
   */
  async pauseSchedule(id: string): Promise<ScheduleActionResult> {
    try {
      const response = await this.client.post<ApiResponse<ScheduleActionResult>>(
        `/schedules/${id}/pause`
      )

      return handleApiResponse(response)
    } catch (error: any) {
      console.error(`Failed to pause schedule: ${id}`, error)
      throw error
    }
  }

  /**
   * Resume a paused schedule
   * Restarts schedule execution
   *
   * @param id - Schedule ID
   * @returns Updated schedule with active status
   */
  async resumeSchedule(id: string): Promise<ScheduleActionResult> {
    try {
      const response = await this.client.post<ApiResponse<ScheduleActionResult>>(
        `/schedules/${id}/resume`
      )

      return handleApiResponse(response)
    } catch (error: any) {
      console.error(`Failed to resume schedule: ${id}`, error)
      throw error
    }
  }

  /**
   * Manually trigger a schedule execution
   * Executes the schedule immediately regardless of its cron schedule
   *
   * @param id - Schedule ID
   * @returns Action result with updated schedule
   */
  async triggerSchedule(id: string): Promise<ScheduleActionResult> {
    try {
      const response = await this.client.post<ApiResponse<ScheduleActionResult>>(
        `/schedules/${id}/trigger`
      )

      return handleApiResponse(response)
    } catch (error: any) {
      console.error(`Failed to trigger schedule: ${id}`, error)
      throw error
    }
  }

  /**
   * Test a schedule's notification configuration
   * Sends test notifications to specified recipients
   *
   * @param id - Schedule ID
   * @param request - Test notification parameters
   * @returns Test execution results
   */
  async testNotification(
    id: string,
    request: TestNotificationRequest
  ): Promise<TestNotificationResponse> {
    try {
      const response = await this.client.post<ApiResponse<TestNotificationResponse>>(
        `/schedules/${id}/test`,
        request
      )

      return handleApiResponse(response)
    } catch (error: any) {
      console.error(`Failed to test notification for schedule: ${id}`, error)
      throw error
    }
  }

  /**
   * Get execution history for a schedule
   * Shows past execution records with success/failure status
   *
   * @param id - Schedule ID
   * @param filter - Optional filters for execution history
   * @returns Paginated execution history
   */
  async getExecutionHistory(
    id: string,
    filter?: ExecutionHistoryFilter
  ): Promise<ExecutionHistoryResponse> {
    try {
      const params = buildQueryParams(filter || {})
      const queryString = params.toString()
      const url = `/schedules/${id}/history${queryString ? `?${queryString}` : ''}`

      const response = await this.client.get<ApiResponse<ExecutionHistoryResponse>>(url)

      return handleApiResponse(response)
    } catch (error: any) {
      console.error(`Failed to fetch execution history for schedule: ${id}`, error)
      throw error
    }
  }

  /**
   * Get execution statistics for a schedule
   * Provides aggregated metrics (success rate, avg duration, etc.)
   *
   * @param id - Schedule ID
   * @returns Execution statistics
   */
  async getExecutionStatistics(id: string): Promise<ExecutionStatistics> {
    try {
      const response = await this.client.get<ApiResponse<ExecutionStatistics>>(
        `/schedules/${id}/statistics`
      )

      return handleApiResponse(response)
    } catch (error: any) {
      console.error(`Failed to fetch execution statistics for schedule: ${id}`, error)
      throw error
    }
  }

  /**
   * Get upcoming scheduled executions
   * Shows next scheduled runs across all schedules
   *
   * @param hours - Optional number of hours to look ahead (default: 24)
   * @returns List of upcoming schedule executions
   */
  async getUpcomingSchedules(hours: number = 24): Promise<UpcomingSchedulesResponse> {
    try {
      const params = new URLSearchParams()
      params.append('hours', hours.toString())

      const response = await this.client.get<ApiResponse<UpcomingSchedulesResponse>>(
        `/schedules/upcoming?${params.toString()}`
      )

      return handleApiResponse(response)
    } catch (error: any) {
      console.error('Failed to fetch upcoming schedules:', error)
      throw error
    }
  }

  /**
   * Get active schedules
   * Convenience method to list only active schedules
   *
   * @returns List of active schedules
   */
  async getActiveSchedules(): Promise<TenantSchedule[]> {
    const response = await this.listSchedules({ status: 'active' as any })
    return response.schedules
  }

  /**
   * Get paused schedules
   * Convenience method to list only paused schedules
   *
   * @returns List of paused schedules
   */
  async getPausedSchedules(): Promise<TenantSchedule[]> {
    const response = await this.listSchedules({ status: 'paused' as any })
    return response.schedules
  }

  /**
   * Get schedules by type
   * Filter schedules by their definition type
   *
   * @param scheduleType - Schedule type to filter by
   * @returns List of schedules of that type
   */
  async getSchedulesByType(scheduleType: string): Promise<TenantSchedule[]> {
    const response = await this.listSchedules({ schedule_type: scheduleType })
    return response.schedules
  }

  /**
   * Check if a schedule has recent failures
   * Helper method to determine if a schedule needs attention
   *
   * @param id - Schedule ID
   * @returns True if schedule has consecutive failures
   */
  async hasRecentFailures(id: string): Promise<boolean> {
    try {
      const schedule = await this.getSchedule(id)
      return schedule.consecutive_failures > 0
    } catch (error) {
      console.error(`Failed to check failures for schedule: ${id}`, error)
      return false
    }
  }

  /**
   * Bulk pause schedules
   * Pause multiple schedules at once
   *
   * @param scheduleIds - Array of schedule IDs to pause
   * @returns Results of bulk operation
   */
  async bulkPauseSchedules(scheduleIds: string[]): Promise<{
    success: number
    failed: number
    results: ScheduleActionResult[]
  }> {
    const results: ScheduleActionResult[] = []
    let successCount = 0
    let failedCount = 0

    for (const id of scheduleIds) {
      try {
        const result = await this.pauseSchedule(id)
        results.push(result)
        // When pauseSchedule doesn't throw, it means the operation succeeded
        // The result object is already unwrapped from the API response
        successCount++
      } catch (error) {
        failedCount++
        results.push({
          success: false,
          message: `Failed to pause schedule: ${error}`,
        })
      }
    }

    return {
      success: successCount,
      failed: failedCount,
      results,
    }
  }

  /**
   * Bulk resume schedules
   * Resume multiple schedules at once
   *
   * @param scheduleIds - Array of schedule IDs to resume
   * @returns Results of bulk operation
   */
  async bulkResumeSchedules(scheduleIds: string[]): Promise<{
    success: number
    failed: number
    results: ScheduleActionResult[]
  }> {
    const results: ScheduleActionResult[] = []
    let successCount = 0
    let failedCount = 0

    for (const id of scheduleIds) {
      try {
        const result = await this.resumeSchedule(id)
        results.push(result)
        // When resumeSchedule doesn't throw, it means the operation succeeded
        // The result object is already unwrapped from the API response
        successCount++
      } catch (error) {
        failedCount++
        results.push({
          success: false,
          message: `Failed to resume schedule: ${error}`,
        })
      }
    }

    return {
      success: successCount,
      failed: failedCount,
      results,
    }
  }

  /**
   * Bulk delete schedules
   * Delete multiple schedules at once
   *
   * @param scheduleIds - Array of schedule IDs to delete
   * @returns Results of bulk operation
   */
  async bulkDeleteSchedules(scheduleIds: string[]): Promise<{
    success: number
    failed: number
    errors: string[]
  }> {
    const errors: string[] = []
    let successCount = 0
    let failedCount = 0

    for (const id of scheduleIds) {
      try {
        await this.deleteSchedule(id)
        successCount++
      } catch (error: any) {
        failedCount++
        errors.push(`Failed to delete schedule ${id}: ${error.message || error}`)
      }
    }

    return {
      success: successCount,
      failed: failedCount,
      errors,
    }
  }

  /**
   * Get calendar events for a date range
   * Returns schedules with is_calendar_event=true for display in calendar view
   *
   * @param startDate - Start date for calendar range
   * @param endDate - End date for calendar range
   * @returns List of calendar events in the specified date range
   */
  async getCalendarEvents(startDate: Date, endDate: Date): Promise<CalendarEvent[]> {
    try {
      const params = new URLSearchParams()
      params.append('start_date', startDate.toISOString())
      params.append('end_date', endDate.toISOString())

      const response = await this.client.get<ApiResponse<CalendarEventsResponse>>(
        `/schedules/calendar?${params.toString()}`
      )

      const data = handleApiResponse(response)
      return data.events
    } catch (error: any) {
      console.error('Failed to fetch calendar events:', error)
      throw error
    }
  }
}

// Export singleton instance
export const tenantScheduleService = new TenantScheduleService()
