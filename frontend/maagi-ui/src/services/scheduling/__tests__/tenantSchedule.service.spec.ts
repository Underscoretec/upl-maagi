/**
 * Unit Tests for TenantScheduleService
 * Tests all tenant schedule API operations
 */

import { describe, it, expect, beforeEach, vi } from 'vitest'
import { tenantScheduleService } from '../tenantSchedule.service'
import type {
  TenantSchedule,
  CreateScheduleRequest,
  UpdateScheduleRequest,
  ListSchedulesResponse,
  TestNotificationRequest,
} from '@/types/scheduling/schedule.types'

// Mock the API client: the service creates its client once at import time,
// so the tests must share that same instance.
const { mockClient } = vi.hoisted(() => ({
  mockClient: {
    get: vi.fn(),
    post: vi.fn(),
    put: vi.fn(),
    delete: vi.fn(),
  },
}))

vi.mock('../../apiClient', () => ({
  createApiClient: vi.fn(() => mockClient),
  handleApiResponse: vi.fn((response) => response.data.data),
  buildQueryParams: vi.fn((params) => new URLSearchParams(params)),
}))

describe('TenantScheduleService', () => {
  beforeEach(() => {
    mockClient.get.mockReset()
    mockClient.post.mockReset()
    mockClient.put.mockReset()
    mockClient.delete.mockReset()
  })

  describe('createSchedule', () => {
    it('should create a new schedule', async () => {
      const request: CreateScheduleRequest = {
        definition_id: 'def-123',
        name: 'Test Schedule',
        description: 'Test description',
        cron_expression: '0 9 * * *',
        timezone: 'America/New_York',
        config: { channel: 'email' },
      }

      const mockSchedule: TenantSchedule = {
        id: 'schedule-123',
        tenant_id: 'tenant-123',
        schedule_definition_id: 'def-123',
        name: 'Test Schedule',
        description: 'Test description',
        cron_expression: '0 9 * * *',
        timezone: 'America/New_York',
        status: 'active',
        config: { channel: 'email' },
        total_executions: 0,
        successful_executions: 0,
        failed_executions: 0,
        consecutive_failures: 0,
        consecutive_successes: 0,
        success_rate: 0,
        failure_rate: 0,
        version: 1,
        created_by: 'user-123',
        created_at: '2025-01-01T00:00:00Z',
        updated_at: '2025-01-01T00:00:00Z',
      }

      mockClient.post.mockResolvedValue({
        data: {
          success: true,
          message: 'Schedule created',
          data: mockSchedule,
        },
      })

      const result = await tenantScheduleService.createSchedule(request)

      expect(mockClient.post).toHaveBeenCalledWith('/schedules', request)
      expect(result).toEqual(mockSchedule)
    })

    it('should handle creation errors', async () => {
      const request: CreateScheduleRequest = {
        definition_id: 'def-123',
        name: 'Test Schedule',
        cron_expression: '0 9 * * *',
      }

      mockClient.post.mockRejectedValue(new Error('Creation failed'))

      await expect(tenantScheduleService.createSchedule(request)).rejects.toThrow('Creation failed')
    })
  })

  describe('listSchedules', () => {
    it('should list schedules with filters', async () => {
      const filter = {
        status: 'active' as any,
        limit: 20,
        offset: 0,
      }

      const mockResponse: ListSchedulesResponse = {
        schedules: [
          {
            id: 'schedule-1',
            tenant_id: 'tenant-123',
            schedule_definition_id: 'def-123',
            name: 'Schedule 1',
            cron_expression: '0 9 * * *',
            timezone: 'America/New_York',
            status: 'active',
            total_executions: 10,
            successful_executions: 8,
            failed_executions: 2,
            consecutive_failures: 0,
            consecutive_successes: 3,
            success_rate: 0.8,
            failure_rate: 0.2,
            version: 1,
            created_by: 'user-123',
            created_at: '2025-01-01T00:00:00Z',
            updated_at: '2025-01-01T00:00:00Z',
          },
        ],
        total: 1,
        limit: 20,
        offset: 0,
      }

      mockClient.get.mockResolvedValue({
        data: {
          success: true,
          message: 'Schedules retrieved',
          data: mockResponse,
        },
      })

      const result = await tenantScheduleService.listSchedules(filter)

      expect(mockClient.get).toHaveBeenCalled()
      expect(result.schedules).toHaveLength(1)
      expect(result.total).toBe(1)
    })

    it('should list schedules without filters', async () => {
      const mockResponse: ListSchedulesResponse = {
        schedules: [],
        total: 0,
      }

      mockClient.get.mockResolvedValue({
        data: {
          success: true,
          message: 'Schedules retrieved',
          data: mockResponse,
        },
      })

      const result = await tenantScheduleService.listSchedules()

      expect(mockClient.get).toHaveBeenCalled()
      expect(result.schedules).toEqual([])
      expect(result.total).toBe(0)
    })
  })

  describe('getSchedule', () => {
    it('should get a schedule by ID', async () => {
      const scheduleId = 'schedule-123'
      const mockSchedule: TenantSchedule = {
        id: scheduleId,
        tenant_id: 'tenant-123',
        schedule_definition_id: 'def-123',
        name: 'Test Schedule',
        cron_expression: '0 9 * * *',
        timezone: 'America/New_York',
        status: 'active',
        total_executions: 5,
        successful_executions: 4,
        failed_executions: 1,
        consecutive_failures: 0,
        consecutive_successes: 2,
        success_rate: 0.8,
        failure_rate: 0.2,
        version: 1,
        created_by: 'user-123',
        created_at: '2025-01-01T00:00:00Z',
        updated_at: '2025-01-01T00:00:00Z',
      }

      mockClient.get.mockResolvedValue({
        data: {
          success: true,
          message: 'Schedule retrieved',
          data: mockSchedule,
        },
      })

      const result = await tenantScheduleService.getSchedule(scheduleId)

      expect(mockClient.get).toHaveBeenCalledWith(`/schedules/${scheduleId}`)
      expect(result).toEqual(mockSchedule)
    })

    it('should handle not found errors', async () => {
      mockClient.get.mockRejectedValue(new Error('Schedule not found'))

      await expect(tenantScheduleService.getSchedule('invalid-id')).rejects.toThrow(
        'Schedule not found'
      )
    })
  })

  describe('updateSchedule', () => {
    it('should update a schedule', async () => {
      const scheduleId = 'schedule-123'
      const request: UpdateScheduleRequest = {
        name: 'Updated Schedule',
        cron_expression: '0 10 * * *',
      }

      const mockSchedule: TenantSchedule = {
        id: scheduleId,
        tenant_id: 'tenant-123',
        schedule_definition_id: 'def-123',
        name: 'Updated Schedule',
        cron_expression: '0 10 * * *',
        timezone: 'America/New_York',
        status: 'active',
        total_executions: 5,
        successful_executions: 4,
        failed_executions: 1,
        consecutive_failures: 0,
        consecutive_successes: 2,
        success_rate: 0.8,
        failure_rate: 0.2,
        version: 2,
        created_by: 'user-123',
        created_at: '2025-01-01T00:00:00Z',
        updated_at: '2025-01-02T00:00:00Z',
      }

      mockClient.put.mockResolvedValue({
        data: {
          success: true,
          message: 'Schedule updated',
          data: mockSchedule,
        },
      })

      const result = await tenantScheduleService.updateSchedule(scheduleId, request)

      expect(mockClient.put).toHaveBeenCalledWith(`/schedules/${scheduleId}`, request)
      expect(result.name).toBe('Updated Schedule')
      expect(result.cron_expression).toBe('0 10 * * *')
    })
  })

  describe('deleteSchedule', () => {
    it('should delete a schedule', async () => {
      const scheduleId = 'schedule-123'

      mockClient.delete.mockResolvedValue({
        data: {
          success: true,
          message: 'Schedule deleted',
          data: undefined,
        },
      })

      await tenantScheduleService.deleteSchedule(scheduleId)

      expect(mockClient.delete).toHaveBeenCalledWith(`/schedules/${scheduleId}`)
    })
  })

  describe('pauseSchedule', () => {
    it('should pause a schedule', async () => {
      const scheduleId = 'schedule-123'
      const mockResult = {
        success: true,
        message: 'Schedule paused',
        schedule: { id: scheduleId, status: 'paused' },
      }

      mockClient.post.mockResolvedValue({
        data: {
          success: true,
          message: 'Schedule paused',
          data: mockResult,
        },
      })

      const result = await tenantScheduleService.pauseSchedule(scheduleId)

      expect(mockClient.post).toHaveBeenCalledWith(`/schedules/${scheduleId}/pause`)
      expect(result.success).toBe(true)
    })
  })

  describe('resumeSchedule', () => {
    it('should resume a schedule', async () => {
      const scheduleId = 'schedule-123'
      const mockResult = {
        success: true,
        message: 'Schedule resumed',
        schedule: { id: scheduleId, status: 'active' },
      }

      mockClient.post.mockResolvedValue({
        data: {
          success: true,
          message: 'Schedule resumed',
          data: mockResult,
        },
      })

      const result = await tenantScheduleService.resumeSchedule(scheduleId)

      expect(mockClient.post).toHaveBeenCalledWith(`/schedules/${scheduleId}/resume`)
      expect(result.success).toBe(true)
    })
  })

  describe('testNotification', () => {
    it('should send test notification', async () => {
      const scheduleId = 'schedule-123'
      const request: TestNotificationRequest = {
        test_recipients: ['test@example.com'],
      }

      const mockResponse = {
        test_execution_id: 'exec-123',
        status: 'completed',
        sent_to: ['test@example.com'],
        results: [
          {
            recipient: 'test@example.com',
            channel: 'email',
            success: true,
          },
        ],
        message: 'Test notification sent',
      }

      mockClient.post.mockResolvedValue({
        data: {
          success: true,
          message: 'Test sent',
          data: mockResponse,
        },
      })

      const result = await tenantScheduleService.testNotification(scheduleId, request)

      expect(mockClient.post).toHaveBeenCalledWith(`/schedules/${scheduleId}/test`, request)
      expect(result.sent_to).toContain('test@example.com')
    })
  })

  describe('getExecutionHistory', () => {
    it('should get execution history for a schedule', async () => {
      const scheduleId = 'schedule-123'
      const mockResponse = {
        executions: [
          {
            id: 'exec-1',
            tenant_schedule_id: scheduleId,
            event_type: 'notification.rent.reminder',
            status: 'completed',
            items_processed: 10,
            items_successful: 9,
            items_failed: 1,
            success_rate: 0.9,
            executed_at: '2025-01-01T09:00:00Z',
          },
        ],
        total: 1,
      }

      mockClient.get.mockResolvedValue({
        data: {
          success: true,
          message: 'History retrieved',
          data: mockResponse,
        },
      })

      const result = await tenantScheduleService.getExecutionHistory(scheduleId)

      expect(mockClient.get).toHaveBeenCalled()
      expect(result.executions).toHaveLength(1)
    })
  })

  describe('bulkOperations', () => {
    it('should bulk pause schedules', async () => {
      const scheduleIds = ['schedule-1', 'schedule-2']

      mockClient.post.mockResolvedValue({
        data: {
          success: true,
          message: 'Schedule paused',
          data: { success: true, message: 'Paused' },
        },
      })

      const result = await tenantScheduleService.bulkPauseSchedules(scheduleIds)

      expect(result.success).toBe(2)
      expect(result.failed).toBe(0)
    })

    it('should handle bulk operation failures', async () => {
      const scheduleIds = ['schedule-1', 'schedule-2']

      mockClient.post
        .mockResolvedValueOnce({
          data: {
            success: true,
            message: 'Paused',
            data: { success: true, message: 'Paused' },
          },
        })
        .mockRejectedValueOnce(new Error('Failed'))

      const result = await tenantScheduleService.bulkPauseSchedules(scheduleIds)

      expect(result.success).toBe(1)
      expect(result.failed).toBe(1)
    })
  })
})
