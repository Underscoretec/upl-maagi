/**
 * Tasks API Service
 *
 * Wraps the tasks module HTTP API (base /api/v1/tasks). Used by the Home
 * "My Work" page's task board.
 *
 * Contract mirrors internal/modules/tasks/interfaces/http (dto.go + task_handler.go):
 *   GET    /tasks            list/query        -> { tasks, total, limit, offset }
 *   GET    /tasks/:id        fetch one         -> Task
 *   POST   /tasks            create            -> Task (201)
 *   PATCH  /tasks/:id        action dispatcher -> Task (200)
 *
 * There is deliberately no DELETE — tasks are cancelled via PATCH action=cancel.
 * Status transitions all go through PATCH with an `action` field, never a verb URL.
 * Requires permission tasks:read (GET) / tasks:write (POST, PATCH).
 *
 * Created: 2026-09-29
 */

import { apiClient } from './apiClient'

/** Task lifecycle status (domain/task.go). Terminal: done, cancelled. */
export type TaskStatus = 'open' | 'in_progress' | 'done' | 'cancelled' | 'snoozed'

/** Task priority (domain/task.go), low → critical ascending. Defaults to "medium". */
export type TaskPriority = 'low' | 'medium' | 'high' | 'critical'

/** Task category (domain/task.go). */
export type TaskCategory =
  | 'maintenance'
  | 'owner_decision'
  | 'collection'
  | 'move_in_out'
  | 'dispute'
  | 'rental'
  | 'general'
  | 'tax'

/** Mirrors the tasks domain Task JSON (snake_case). omitempty fields are optional. */
export interface Task {
  id: string
  created_at: string
  updated_at: string
  created_by: string
  tenant_id: string
  version: number
  assignee_user_id?: string
  category: TaskCategory
  title: string
  description?: string
  related_entity_type?: string
  related_entity_id?: string
  status: TaskStatus
  priority: TaskPriority
  due_at?: string
  snoozed_until?: string
  completed_at?: string
  reminder_sent_at?: string
  overdue_notified_at?: string
  /** The module that opens and closes the task (`tax`); absent for a task people manage. */
  source?: string
  /** What a sourced task is about: `<kind>:<record id>`. */
  source_key?: string
  /** Values a sourced task is worded with; `kind` names the task. */
  source_params?: Record<string, unknown>
  /** Minutes an agent spent on the task. */
  time_spent_minutes?: number
}

/** Mirrors TaskListResponse (dto.go). */
export interface TaskListResponse {
  tasks: Task[]
  total: number
  limit: number
  offset: number
}

/** Query params for GET /tasks. status/category accept comma-separated lists. */
export interface ListTasksParams {
  assignee_user_id?: string
  /** Only unassigned tasks (the agency queue). Ignored when assignee_user_id is set. */
  unassigned?: boolean
  status?: string
  category?: string
  overdue?: boolean
  related_entity_type?: string
  related_entity_id?: string
  /** Only tasks a module opened (`tax`). */
  source?: string
  source_key_prefix?: string
  limit?: number
  offset?: number
}

/** Mirrors CreateTaskRequest (dto.go). category + title required. */
export interface CreateTaskRequest {
  category: TaskCategory
  title: string
  description?: string
  priority?: TaskPriority
  assignee_user_id?: string
  related_entity_type?: string
  related_entity_id?: string
  due_at?: string
}

/** PATCH action verbs accepted by the task handler. */
export type TaskAction = 'assign' | 'reassign' | 'start' | 'complete' | 'snooze' | 'cancel' | 'set_time_spent'

/** Mirrors PatchTaskRequest (dto.go). */
export interface PatchTaskRequest {
  action: TaskAction
  assignee_user_id?: string
  snoozed_until?: string
  reason?: string
  time_spent_minutes?: number | null
}

interface ApiEnvelope<T> {
  success: boolean
  message: string
  data: T
}

/** List/query tasks. */
export const listTasks = async (params?: ListTasksParams): Promise<TaskListResponse> => {
  const response = await apiClient.get<ApiEnvelope<TaskListResponse>>('/tasks', { params })
  return response.data.data
}

/** Fetch a single task by id. */
export const getTask = async (id: string): Promise<Task> => {
  const response = await apiClient.get<ApiEnvelope<Task>>(`/tasks/${id}`)
  return response.data.data
}

/** Create a new task. */
export const createTask = async (body: CreateTaskRequest): Promise<Task> => {
  const response = await apiClient.post<ApiEnvelope<Task>>('/tasks', body)
  return response.data.data
}

/** Apply an action (assign/start/complete/snooze/cancel) to a task. */
export const patchTask = async (id: string, body: PatchTaskRequest): Promise<Task> => {
  const response = await apiClient.patch<ApiEnvelope<Task>>(`/tasks/${id}`, body)
  return response.data.data
}

// --- Action convenience wrappers -------------------------------------------

/** Move an open/snoozed task to in_progress. */
export const startTask = (id: string): Promise<Task> => patchTask(id, { action: 'start' })

/** Mark a task done. */
export const completeTask = (id: string): Promise<Task> => patchTask(id, { action: 'complete' })

/** Reassign a task to another user. */
export const assignTask = (id: string, assigneeUserId: string): Promise<Task> =>
  patchTask(id, { action: 'assign', assignee_user_id: assigneeUserId })

/** Snooze a task until an RFC3339 instant in the future. */
export const snoozeTask = (id: string, snoozedUntil: string): Promise<Task> =>
  patchTask(id, { action: 'snooze', snoozed_until: snoozedUntil })

/** Cancel a task with an optional reason. */
export const cancelTask = (id: string, reason?: string): Promise<Task> =>
  patchTask(id, { action: 'cancel', reason })

export const tasksApi = {
  listTasks,
  getTask,
  createTask,
  patchTask,
  startTask,
  completeTask,
  assignTask,
  snoozeTask,
  cancelTask
}
