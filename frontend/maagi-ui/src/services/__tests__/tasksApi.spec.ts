import { describe, it, expect, vi, beforeEach } from 'vitest'
import type { Task, TaskListResponse } from '../tasksApi'

vi.mock('../apiClient', () => ({
  apiClient: {
    get: vi.fn(),
    post: vi.fn(),
    patch: vi.fn(),
  },
}))

// Home UI workstream — Slice 2 (Home > My Work). Locks in the wire contract
// for the tasks module HTTP API (/api/v1/tasks). Status transitions go through
// PATCH with an `action` field; there is no DELETE.
describe('tasksApi', () => {
  let apiClientMock: Record<string, ReturnType<typeof vi.fn>>

  const mockTask: Task = {
    id: 'task-1',
    created_at: '2026-09-29T09:00:00Z',
    updated_at: '2026-09-29T09:00:00Z',
    created_by: 'user-1',
    tenant_id: 'tenant-1',
    version: 1,
    category: 'general',
    title: 'Follow up with owner',
    status: 'open',
    priority: 'normal',
  }

  beforeEach(async () => {
    vi.clearAllMocks()
    const mod = await import('../apiClient')
    apiClientMock = mod.apiClient as unknown as Record<string, ReturnType<typeof vi.fn>>
  })

  it('lists tasks, forwarding query params and unwrapping data', async () => {
    const list: TaskListResponse = { tasks: [mockTask], total: 1, limit: 100, offset: 0 }
    apiClientMock.get.mockResolvedValue({ data: { success: true, message: 'OK', data: list } })

    const { tasksApi } = await import('../tasksApi')
    const result = await tasksApi.listTasks({
      assignee_user_id: 'user-1',
      status: 'open,in_progress',
      limit: 100,
    })

    expect(apiClientMock.get).toHaveBeenCalledWith('/tasks', {
      params: { assignee_user_id: 'user-1', status: 'open,in_progress', limit: 100 },
    })
    expect(result).toEqual(list)
  })

  it('creates a task via POST and returns the created task', async () => {
    apiClientMock.post.mockResolvedValue({ data: { success: true, message: 'OK', data: mockTask } })

    const { tasksApi } = await import('../tasksApi')
    const result = await tasksApi.createTask({ category: 'general', title: 'Follow up with owner' })

    expect(apiClientMock.post).toHaveBeenCalledWith('/tasks', {
      category: 'general',
      title: 'Follow up with owner',
    })
    expect(result).toEqual(mockTask)
  })

  it('completes a task via PATCH action=complete', async () => {
    const done: Task = { ...mockTask, status: 'done', completed_at: '2026-09-29T10:00:00Z' }
    apiClientMock.patch.mockResolvedValue({ data: { success: true, message: 'OK', data: done } })

    const { tasksApi } = await import('../tasksApi')
    const result = await tasksApi.completeTask('task-1')

    expect(apiClientMock.patch).toHaveBeenCalledWith('/tasks/task-1', { action: 'complete' })
    expect(result.status).toBe('done')
  })

  it('assigns a task via PATCH action=assign with assignee_user_id', async () => {
    apiClientMock.patch.mockResolvedValue({
      data: { success: true, message: 'OK', data: { ...mockTask, assignee_user_id: 'user-2' } },
    })

    const { tasksApi } = await import('../tasksApi')
    await tasksApi.assignTask('task-1', 'user-2')

    expect(apiClientMock.patch).toHaveBeenCalledWith('/tasks/task-1', {
      action: 'assign',
      assignee_user_id: 'user-2',
    })
  })

  it('snoozes a task via PATCH action=snooze with snoozed_until', async () => {
    apiClientMock.patch.mockResolvedValue({
      data: { success: true, message: 'OK', data: { ...mockTask, status: 'snoozed' } },
    })

    const { tasksApi } = await import('../tasksApi')
    await tasksApi.snoozeTask('task-1', '2026-09-30T09:00:00Z')

    expect(apiClientMock.patch).toHaveBeenCalledWith('/tasks/task-1', {
      action: 'snooze',
      snoozed_until: '2026-09-30T09:00:00Z',
    })
  })

  it('cancels a task via PATCH action=cancel with an optional reason', async () => {
    apiClientMock.patch.mockResolvedValue({
      data: { success: true, message: 'OK', data: { ...mockTask, status: 'cancelled' } },
    })

    const { tasksApi } = await import('../tasksApi')
    await tasksApi.cancelTask('task-1', 'no longer needed')

    expect(apiClientMock.patch).toHaveBeenCalledWith('/tasks/task-1', {
      action: 'cancel',
      reason: 'no longer needed',
    })
  })
})
