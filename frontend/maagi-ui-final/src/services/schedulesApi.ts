import { apiClient } from './apiClient'
import { eventBus } from '@/utils/event-bus'
import { toast } from '@/utils/toast'
import type {
  CreateScheduleRequest,
  UpdateScheduleRequest,
  CreateCalendarEventRequest,
  TestExecutionRequest,
  TestExecutionResponse,
  ScheduleListResponse,
  ScheduleDefinitionListResponse,
  ScheduleDetailResponse,
  ScheduleDefinitionResponse,
  ExecutionHistoryResponse,
  UpcomingSchedulesResponse,
  CalendarEventsResponse,
  CronStatusResponse,
  ScheduleFilters,
  ScheduleDefinitionFilters,
} from '@/types/schedule'
import type { AxiosError } from 'axios'

class SchedulesApiService {
  private client = apiClient

  // ==================== SCHEDULE DEFINITIONS ====================

  /**
   * Get all schedule definitions (templates)
   */
  async getScheduleDefinitions(
    filters?: ScheduleDefinitionFilters,
  ): Promise<ScheduleDefinitionListResponse> {
    try {
      const params: Record<string, unknown> = {}
      if (filters?.category) params.category = filters.category
      if (filters?.active_only !== undefined) params.active_only = filters.active_only

      const response = await this.client.get('/schedules/definitions', { params })

      const responseData = response.data?.data || response.data

      return {
        success: true,
        message: response.data?.message || 'Schedule definitions retrieved successfully',
        data: {
          definitions: responseData.definitions || [],
          total: responseData.total || 0,
        },
      }
    } catch (error: unknown) {
      console.error('Failed to fetch schedule definitions:', error)
      const errorObj = error instanceof Error ? error : new Error(String(error))
      eventBus.emit('error:api', { error: errorObj, context: 'getScheduleDefinitions' })
      const axiosError = error as AxiosError<{ message?: string }>
      throw new Error(axiosError?.response?.data?.message || 'Failed to fetch schedule definitions')
    }
  }

  /**
   * Get a specific schedule definition by type
   */
  async getScheduleDefinitionByType(type: string): Promise<ScheduleDefinitionResponse> {
    try {
      const response = await this.client.get(`/schedules/definitions/${type}`)

      return {
        success: true,
        message: response.data?.message || 'Schedule definition retrieved successfully',
        data: response.data?.data || response.data,
      }
    } catch (error: unknown) {
      console.error('Failed to fetch schedule definition:', error)
      const errorObj = error instanceof Error ? error : new Error(String(error))
      eventBus.emit('error:api', { error: errorObj, context: 'getScheduleDefinitionByType' })
      const axiosError = error as AxiosError<{ message?: string }>
      throw new Error(axiosError?.response?.data?.message || 'Failed to fetch schedule definition')
    }
  }

  // ==================== TENANT SCHEDULES (CRUD) ====================

  /**
   * Get all schedules for the current tenant
   */
  async getSchedules(filters?: ScheduleFilters): Promise<ScheduleListResponse> {
    try {
      const params: Record<string, unknown> = {}
      if (filters?.status) params.status = filters.status
      if (filters?.limit) params.limit = filters.limit
      if (filters?.offset) params.offset = filters.offset

      const response = await this.client.get('/schedules', { params })

      const responseData = response.data?.data || response.data

      // Map schedules to ensure all required fields are present
      const mappedSchedules = (responseData.items || responseData.schedules || []).map((schedule: any) => {
        // Determine occurrence_type based on cron_expression
        const hasCronExpression = schedule.cron_expression && schedule.cron_expression.trim() !== ''
        const occurrence_type = hasCronExpression ? 'recurring' : 'one_time'
        
        // Get schedule_type from schedule_definition_id or use a default
        // If schedule_type is missing, we'll need to fetch it or use a default
        const schedule_type = schedule.schedule_type || 'general'

        return {
          ...schedule,
          occurrence_type,
          schedule_type,
          // Ensure optional fields have defaults
          description: schedule.description || undefined,
          config: schedule.config || {},
          is_all_day: schedule.is_all_day ?? false,
          is_calendar_event: schedule.is_calendar_event ?? false,
        }
      })

      return {
        success: true,
        message: response.data?.message || 'Schedules retrieved successfully',
        data: {
          schedules: mappedSchedules,
          total: responseData.total || 0,
          limit: responseData.limit || filters?.limit || 20,
          offset: responseData.offset || filters?.offset || 0,
        },
      }
    } catch (error: unknown) {
      console.error('Failed to fetch schedules:', error)
      const errorObj = error instanceof Error ? error : new Error(String(error))
      eventBus.emit('error:api', { error: errorObj, context: 'getSchedules' })
      const axiosError = error as AxiosError<{ message?: string }>
      throw new Error(axiosError?.response?.data?.message || 'Failed to fetch schedules')
    }
  }

  /**
   * Get a specific schedule by ID
   */
  async getScheduleById(scheduleId: string): Promise<ScheduleDetailResponse> {
    try {
      const response = await this.client.get(`/schedules/${scheduleId}`)

      const scheduleData = response.data?.data || response.data
      
      // Map schedule to ensure all required fields are present
      const hasCronExpression = scheduleData.cron_expression && scheduleData.cron_expression.trim() !== ''
      const occurrence_type = hasCronExpression ? 'recurring' : 'one_time'
      const schedule_type = scheduleData.schedule_type || 'general'

      const mappedSchedule = {
        ...scheduleData,
        occurrence_type,
        schedule_type,
        description: scheduleData.description || undefined,
        config: scheduleData.config || {},
        is_all_day: scheduleData.is_all_day ?? false,
        is_calendar_event: scheduleData.is_calendar_event ?? false,
      }

      return {
        success: true,
        message: response.data?.message || 'Schedule retrieved successfully',
        data: mappedSchedule,
      }
    } catch (error: unknown) {
      console.error('Failed to fetch schedule:', error)
      const errorObj = error instanceof Error ? error : new Error(String(error))
      eventBus.emit('error:api', { error: errorObj, context: 'getScheduleById' })
      const axiosError = error as AxiosError<{ message?: string }>
      throw new Error(axiosError?.response?.data?.message || 'Failed to fetch schedule')
    }
  }

  /**
   * Create a new schedule
   */
  async createSchedule(data: CreateScheduleRequest): Promise<ScheduleDetailResponse> {
    try {
      const response = await this.client.post('/schedules', data)

      const schedule = response.data?.data || response.data

      // Emit event for real-time updates
      eventBus.emit('schedule:created', { schedule })

      toast.success({
        key: 'toasts.schedules.created',
        fallback: 'Schedule created successfully',
      })

      return {
        success: true,
        message: response.data?.message || 'Schedule created successfully',
        data: schedule,
      }
    } catch (error: unknown) {
      console.error('Failed to create schedule:', error)
      const errorObj = error instanceof Error ? error : new Error(String(error))
      eventBus.emit('error:api', { error: errorObj, context: 'createSchedule' })
      toast.error({
        key: 'toasts.schedules.createFailed',
        fallback:
          (error as AxiosError<{ message?: string }>)?.response?.data?.message ||
          'Failed to create schedule',
      })
      const axiosError = error as AxiosError<{ message?: string }>
      throw new Error(axiosError?.response?.data?.message || 'Failed to create schedule')
    }
  }

  /**
   * Update an existing schedule
   */
  async updateSchedule(
    scheduleId: string,
    data: UpdateScheduleRequest,
  ): Promise<ScheduleDetailResponse> {
    try {
      const response = await this.client.put(`/schedules/${scheduleId}`, data)

      const schedule = response.data?.data || response.data

      // Emit event for real-time updates
      eventBus.emit('schedule:updated', { schedule })

      toast.success({
        key: 'toasts.schedules.updated',
        fallback: 'Schedule updated successfully',
      })

      return {
        success: true,
        message: response.data?.message || 'Schedule updated successfully',
        data: schedule,
      }
    } catch (error: unknown) {
      console.error('Failed to update schedule:', error)
      const errorObj = error instanceof Error ? error : new Error(String(error))
      eventBus.emit('error:api', { error: errorObj, context: 'updateSchedule' })
      toast.error({
        key: 'toasts.schedules.updateFailed',
        fallback:
          (error as AxiosError<{ message?: string }>)?.response?.data?.message ||
          'Failed to update schedule',
      })
      const axiosError = error as AxiosError<{ message?: string }>
      throw new Error(axiosError?.response?.data?.message || 'Failed to update schedule')
    }
  }

  /**
   * Delete a schedule (soft delete - sets status to cancelled)
   */
  async deleteSchedule(scheduleId: string): Promise<void> {
    try {
      await this.client.delete(`/schedules/${scheduleId}`)

      // Emit event for real-time updates
      eventBus.emit('schedule:deleted', { scheduleId })

      toast.success({
        key: 'toasts.schedules.deleted',
        fallback: 'Schedule deleted successfully',
      })
    } catch (error: unknown) {
      console.error('Failed to delete schedule:', error)
      const errorObj = error instanceof Error ? error : new Error(String(error))
      eventBus.emit('error:api', { error: errorObj, context: 'deleteSchedule' })
      toast.error({
        key: 'toasts.schedules.deleteFailed',
        fallback:
          (error as AxiosError<{ message?: string }>)?.response?.data?.message ||
          'Failed to delete schedule',
      })
      const axiosError = error as AxiosError<{ message?: string }>
      throw new Error(axiosError?.response?.data?.message || 'Failed to delete schedule')
    }
  }

  // ==================== SCHEDULE CONTROL ====================

  /**
   * Pause an active schedule
   */
  async pauseSchedule(scheduleId: string): Promise<ScheduleDetailResponse> {
    try {
      const response = await this.client.post(`/schedules/${scheduleId}/pause`)

      const schedule = response.data?.data || response.data

      eventBus.emit('schedule:paused', { schedule })

      toast.success({
        key: 'toasts.schedules.paused',
        fallback: 'Schedule paused successfully',
      })

      return {
        success: true,
        message: response.data?.message || 'Schedule paused successfully',
        data: schedule,
      }
    } catch (error: unknown) {
      console.error('Failed to pause schedule:', error)
      const errorObj = error instanceof Error ? error : new Error(String(error))
      eventBus.emit('error:api', { error: errorObj, context: 'pauseSchedule' })
      toast.error({
        key: 'toasts.schedules.pauseFailed',
        fallback:
          (error as AxiosError<{ message?: string }>)?.response?.data?.message ||
          'Failed to pause schedule',
      })
      const axiosError = error as AxiosError<{ message?: string }>
      throw new Error(axiosError?.response?.data?.message || 'Failed to pause schedule')
    }
  }

  /**
   * Trigger schedule execution immediately (e.g. for testing invoice generation).
   * POST /api/v1/schedules/{id}/run-now?force=true
   */
  async runScheduleNow(scheduleId: string, force = true): Promise<{ execution_id?: string; status?: string; triggered_at?: string }> {
    try {
      const response = await this.client.post(`/schedules/${scheduleId}/run-now`, null, {
        params: { force: force },
      })
      const data = response.data?.data || response.data
      eventBus.emit('schedule:run-now', { scheduleId, execution: data })
      toast.success({
        key: 'toasts.schedules.runNowSuccess',
        fallback: 'Schedule run triggered',
      })
      return data
    } catch (error: unknown) {
      console.error('Failed to run schedule now:', error)
      const errorObj = error instanceof Error ? error : new Error(String(error))
      eventBus.emit('error:api', { error: errorObj, context: 'runScheduleNow' })
      toast.error({
        key: 'toasts.schedules.runNowFailed',
        fallback: (error as AxiosError<{ message?: string }>)?.response?.data?.message || 'Failed to run schedule',
      })
      const axiosError = error as AxiosError<{ message?: string }>
      throw new Error(axiosError?.response?.data?.message || 'Failed to run schedule now')
    }
  }

  /**
   * Resume a paused schedule
   */
  async resumeSchedule(scheduleId: string): Promise<ScheduleDetailResponse> {
    try {
      const response = await this.client.post(`/schedules/${scheduleId}/resume`)

      const schedule = response.data?.data || response.data

      eventBus.emit('schedule:resumed', { schedule })

      toast.success({
        key: 'toasts.schedules.resumed',
        fallback: 'Schedule resumed successfully',
      })

      return {
        success: true,
        message: response.data?.message || 'Schedule resumed successfully',
        data: schedule,
      }
    } catch (error: unknown) {
      console.error('Failed to resume schedule:', error)
      const errorObj = error instanceof Error ? error : new Error(String(error))
      eventBus.emit('error:api', { error: errorObj, context: 'resumeSchedule' })
      toast.error({
        key: 'toasts.schedules.resumeFailed',
        fallback:
          (error as AxiosError<{ message?: string }>)?.response?.data?.message ||
          'Failed to resume schedule',
      })
      const axiosError = error as AxiosError<{ message?: string }>
      throw new Error(axiosError?.response?.data?.message || 'Failed to resume schedule')
    }
  }

  // ==================== EXECUTION HISTORY ====================

  /**
   * Get execution history for a schedule
   */
  async getExecutionHistory(
    scheduleId: string,
    limit = 20,
    offset = 0,
  ): Promise<ExecutionHistoryResponse> {
    try {
      const response = await this.client.get(`/schedules/${scheduleId}/history`, {
        params: { limit, offset },
      })

      const responseData = response.data?.data || response.data

      return {
        success: true,
        message: response.data?.message || 'Execution history retrieved successfully',
        data: {
          executions: responseData.executions || [],
          total: responseData.total || 0,
          limit: responseData.limit || limit,
          offset: responseData.offset || offset,
        },
      }
    } catch (error: unknown) {
      console.error('Failed to fetch execution history:', error)
      const errorObj = error instanceof Error ? error : new Error(String(error))
      eventBus.emit('error:api', { error: errorObj, context: 'getExecutionHistory' })
      const axiosError = error as AxiosError<{ message?: string }>
      throw new Error(axiosError?.response?.data?.message || 'Failed to fetch execution history')
    }
  }

  // ==================== UPCOMING & CALENDAR ====================

  /**
   * Get upcoming schedules
   */
  async getUpcomingSchedules(hours = 24): Promise<UpcomingSchedulesResponse> {
    try {
      const response = await this.client.get('/schedules/upcoming', {
        params: { hours },
      })

      const responseData = response.data?.data || response.data

      return {
        success: true,
        message: response.data?.message || 'Upcoming schedules retrieved successfully',
        data: {
          schedules: responseData.items || responseData.schedules || [],
          total: responseData.total || 0,
        },
      }
    } catch (error: unknown) {
      console.error('Failed to fetch upcoming schedules:', error)
      const errorObj = error instanceof Error ? error : new Error(String(error))
      eventBus.emit('error:api', { error: errorObj, context: 'getUpcomingSchedules' })
      const axiosError = error as AxiosError<{ message?: string }>
      throw new Error(axiosError?.response?.data?.message || 'Failed to fetch upcoming schedules')
    }
  }

  /**
   * Get calendar events for a date range
   */
  async getCalendarEvents(startDate: string, endDate: string): Promise<CalendarEventsResponse> {
    try {
      const response = await this.client.get('/schedules/calendar', {
        params: {
          start_date: startDate,
          end_date: endDate,
        },
      })

      return {
        success: true,
        message: response.data?.message || 'Calendar events retrieved successfully',
        data: response.data?.data || response.data || [],
      }
    } catch (error: unknown) {
      console.error('Failed to fetch calendar events:', error)
      const errorObj = error instanceof Error ? error : new Error(String(error))
      eventBus.emit('error:api', { error: errorObj, context: 'getCalendarEvents' })
      const axiosError = error as AxiosError<{ message?: string }>
      throw new Error(axiosError?.response?.data?.message || 'Failed to fetch calendar events')
    }
  }

  // ==================== CALENDAR EVENTS ====================

  /**
   * Create a one-time calendar event
   */
  async createCalendarEvent(data: CreateCalendarEventRequest): Promise<ScheduleDetailResponse> {
    try {
      const response = await this.client.post('/schedules/events', data)

      const schedule = response.data?.data || response.data

      eventBus.emit('schedule:created', { schedule })
      eventBus.emit('calendar:event:created', { event: schedule })

      toast.success({
        key: 'toasts.schedules.calendarEventCreated',
        fallback: 'Calendar event created successfully',
      })

      return {
        success: true,
        message: response.data?.message || 'Calendar event created successfully',
        data: schedule,
      }
    } catch (error: unknown) {
      console.error('Failed to create calendar event:', error)
      const errorObj = error instanceof Error ? error : new Error(String(error))
      eventBus.emit('error:api', { error: errorObj, context: 'createCalendarEvent' })
      toast.error({
        key: 'toasts.schedules.calendarEventCreateFailed',
        fallback:
          (error as AxiosError<{ message?: string }>)?.response?.data?.message ||
          'Failed to create calendar event',
      })
      const axiosError = error as AxiosError<{ message?: string }>
      throw new Error(axiosError?.response?.data?.message || 'Failed to create calendar event')
    }
  }

  // ==================== TESTING ====================

  /**
   * Trigger a test execution of a schedule
   */
  async testExecution(
    scheduleId: string,
    data: TestExecutionRequest,
  ): Promise<TestExecutionResponse> {
    try {
      const response = await this.client.post(`/schedules/${scheduleId}/test`, data)

      const testResult = response.data?.data || response.data

      toast.success({
        key: 'toasts.schedules.testExecuted',
        fallback: 'Test execution initiated successfully',
      })

      return testResult
    } catch (error: unknown) {
      console.error('Failed to test execution:', error)
      const errorObj = error instanceof Error ? error : new Error(String(error))
      eventBus.emit('error:api', { error: errorObj, context: 'testExecution' })
      toast.error({
        key: 'toasts.schedules.testExecutionFailed',
        fallback:
          (error as AxiosError<{ message?: string }>)?.response?.data?.message ||
          'Failed to test execution',
      })
      const axiosError = error as AxiosError<{ message?: string }>
      throw new Error(axiosError?.response?.data?.message || 'Failed to test execution')
    }
  }

  // ==================== DEBUG ====================

  /**
   * Get cron scheduler status (admin only)
   */
  async getCronStatus(): Promise<CronStatusResponse> {
    try {
      const response = await this.client.get('/schedules/debug/cron-status')

      return {
        success: true,
        message: response.data?.message || 'Cron status retrieved successfully',
        data: response.data?.data || response.data,
      }
    } catch (error: unknown) {
      console.error('Failed to fetch cron status:', error)
      const errorObj = error instanceof Error ? error : new Error(String(error))
      eventBus.emit('error:api', { error: errorObj, context: 'getCronStatus' })
      const axiosError = error as AxiosError<{ message?: string }>
      throw new Error(axiosError?.response?.data?.message || 'Failed to fetch cron status')
    }
  }
}

export const schedulesApi = new SchedulesApiService()
