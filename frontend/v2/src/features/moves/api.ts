import { api, ApiError } from '@/lib/api'

import type { ApiMoveList, CreateMovePayload, MoveFilters, MovePage, MoveSummary } from './types'

export const MOVES_PAGE_SIZE = 20
export const MOVES_PAGE_SIZES = [10, 20, 50, 100] as const

export const moveKeys = {
  all: ['moves'] as const,
  list: (filters: MoveFilters) => [...moveKeys.all, 'list', filters] as const,
  summary: () => [...moveKeys.all, 'summary'] as const,
  leaseOptions: (search: string) => [...moveKeys.all, 'lease-options', search] as const,
}

const text = (value: unknown) => (typeof value === 'string' ? value.trim() : '')
/** Not a date, or the API's empty one (year 1). */
const date = (value: unknown) => (new Date(text(value)).getUTCFullYear() > 1 ? text(value) : '')
const unreadable = () => new ApiError(502, 'invalid_response', 'The handovers cannot be read')

/** A list with rows none of which can be read is an error, not "no handovers". */
export function toMovePage(data: ApiMoveList | null, requested: number): MovePage {
  const source = data?.items
  const total = data?.total
  if (!data || source === undefined || typeof total !== 'number') throw unreadable()
  const rows = (Array.isArray(source) ? source : [])
    .filter((row) => text(row?.id))
    .map((row) => ({
      id: text(row.id),
      direction: text(row.direction),
      status: text(row.status),
      scheduledAt: date(row.scheduled_at),
      renter: text(row.renter_name),
      salutation: text(row.renter_salutation),
      property: text(row.property_title),
    }))
  if ((source !== null && !Array.isArray(source)) || (source?.length && !rows.length)) {
    throw unreadable()
  }
  const pageSize = data.page_size || requested
  return { rows, total, pageSize, totalPages: Math.max(1, Math.ceil(total / pageSize)) }
}

export async function listMoves(filters: MoveFilters, signal?: AbortSignal) {
  const data = await api.get<ApiMoveList | null>('/move-events', {
    query: {
      direction: filters.direction,
      status: filters.status,
      page: filters.page,
      page_size: filters.pageSize,
    },
    signal,
  })
  return toMovePage(data, filters.pageSize)
}

/** A missing figure is an error: zeros would say there is nothing to do. */
export async function getMoveSummary(signal?: AbortSignal): Promise<MoveSummary> {
  const data = await api.get<Record<string, unknown> | null>('/move-events/summary', { signal })
  const figure = (name: string) => {
    const value = data?.[name]
    if (typeof value !== 'number') throw unreadable()
    return value
  }
  return {
    moveIns: figure('scheduled_move_ins'),
    moveOuts: figure('scheduled_move_outs'),
    inProgress: figure('in_progress'),
    overdue: figure('overdue'),
    completed: figure('completed_recent'),
  }
}

export const createMove = (payload: CreateMovePayload) => api.post<unknown>('/move-events', payload)
