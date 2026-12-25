import { api, isApiError, type Paginated } from '@/lib/api'
import type {
  ApiExecution,
  ApiSchedule,
  ApiScheduleDefinition,
  CreateSchedulePayload,
  ScheduleListFilters,
  UpdateSchedulePayload,
} from './types'

/**
 * The scheduling endpoints. The server checks sign-in and agency on them, but
 * no permission (docs/SCHEDULES_CALENDAR_PLAN.md §8).
 */

export const SCHEDULES_PAGE_SIZE = 20
export const HISTORY_PAGE_SIZE = 10
export const SEARCH_MAX_LENGTH = 100

export const scheduleKeys = {
  all: ['schedules'] as const,
  lists: () => [...scheduleKeys.all, 'list'] as const,
  list: (filters: ScheduleListFilters) => [...scheduleKeys.lists(), filters] as const,
  count: (status: string) => [...scheduleKeys.all, 'count', status] as const,
  detail: (id: string) => [...scheduleKeys.all, 'detail', id] as const,
  history: (id: string) => [...scheduleKeys.detail(id), 'history'] as const,
  // Outside `all`: an action on a schedule does not change the types.
  definitions: (category = '') => ['schedule-definitions', category] as const,
}

const path = (id: string) => `/schedules/${encodeURIComponent(id)}`

export async function listDefinitions(signal?: AbortSignal, category?: string) {
  const data = await api.get<{ definitions: ApiScheduleDefinition[] | null }>(
    '/schedules/definitions',
    { query: { active_only: true, category }, signal },
  )
  return data.definitions ?? []
}

interface ApiScheduleList {
  schedules: ApiSchedule[] | null
  total: number
}

/** GET /schedules pages with limit/offset; converted to our one page shape. */
export async function listSchedules(
  filters: ScheduleListFilters,
  signal?: AbortSignal,
): Promise<Paginated<ApiSchedule>> {
  const data = await api.get<ApiScheduleList>('/schedules', {
    query: {
      status: filters.status,
      // Not in the API yet: the backend team is adding it.
      q: filters.search,
      limit: SCHEDULES_PAGE_SIZE,
      offset: (filters.page - 1) * SCHEDULES_PAGE_SIZE,
    },
    signal,
  })
  return {
    items: data.schedules ?? [],
    total: data.total,
    page: filters.page,
    pageSize: SCHEDULES_PAGE_SIZE,
    totalPages: Math.ceil(data.total / SCHEDULES_PAGE_SIZE),
  }
}

/** The server's count for a status ('' = all): one row asked for, the total read. */
export async function countSchedules(status: string, signal?: AbortSignal) {
  const data = await api.get<ApiScheduleList>('/schedules', {
    query: { status, limit: 1 },
    signal,
  })
  return data.total
}

export const getSchedule = (id: string, signal?: AbortSignal) =>
  api.get<ApiSchedule>(path(id), { signal })

export const createSchedule = (payload: CreateSchedulePayload) =>
  api.post<ApiSchedule>('/schedules', payload)

export const updateSchedule = (id: string, payload: UpdateSchedulePayload) =>
  api.put<ApiSchedule>(path(id), payload)

export const SCHEDULE_ACTIONS = ['pause', 'resume', 'run', 'delete'] as const
export type ScheduleAction = (typeof SCHEDULE_ACTIONS)[number]

export function runScheduleAction(id: string, action: ScheduleAction): Promise<unknown> {
  if (action === 'delete') return api.delete(path(id))
  // Without force the server only runs a schedule that is already due.
  if (action === 'run')
    return api.post(`${path(id)}/run-now`, undefined, { query: { force: true } })
  return api.post(`${path(id)}/${action}`)
}

export async function getScheduleHistory(id: string, offset: number, signal?: AbortSignal) {
  const data = await api.get<{ executions: ApiExecution[] | null; total: number }>(
    `${path(id)}/history`,
    { query: { limit: HISTORY_PAGE_SIZE, offset }, signal },
  )
  return { executions: data.executions ?? [], total: data.total, offset }
}

/** The i18n key for a failure. The server's own message is never shown. */
export function scheduleErrorKey(error: unknown, fallback = 'schedules.errors.action'): string {
  if (!isApiError(error)) return fallback
  if (error.status === 0) return 'schedules.errors.network'
  if (error.status === 403) return 'schedules.errors.forbidden'
  if (error.status === 404) return 'schedules.errors.notFound'
  if (error.status === 409) return 'schedules.errors.conflict'
  return fallback
}
