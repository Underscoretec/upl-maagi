import { api, ApiError } from '@/lib/api'

import type {
  ApiConditionReport,
  ApiMoveDetail,
  ApiMoveEvent,
  ApiMoveList,
  CreateMovePayload,
  MoveAction,
  MoveDetail,
  MoveFilters,
  MovePage,
  MoveSummary,
} from './types'

export const MOVES_PAGE_SIZE = 20
export const MOVES_PAGE_SIZES = [10, 20, 50, 100] as const

export const moveKeys = {
  all: ['moves'] as const,
  list: (filters: MoveFilters) => [...moveKeys.all, 'list', filters] as const,
  summary: () => [...moveKeys.all, 'summary'] as const,
  detail: (id: string) => [...moveKeys.all, 'detail', id] as const,
  leaseOptions: (search: string) => [...moveKeys.all, 'lease-options', search] as const,
}

const text = (value: unknown) => (typeof value === 'string' ? value.trim() : '')
/** Not a date, or the API's empty one (year 1). */
const date = (value: unknown) => (new Date(text(value)).getUTCFullYear() > 1 ? text(value) : '')
const unreadable = () => new ApiError(502, 'invalid_response', 'The handovers cannot be read')

const toRow = (row: ApiMoveEvent) => ({
  id: text(row.id),
  direction: text(row.direction),
  status: text(row.status),
  scheduledAt: date(row.scheduled_at),
  renter: text(row.renter_name),
  salutation: text(row.renter_salutation),
  property: text(row.property_title),
})

/** A list with rows none of which can be read is an error, not "no handovers". */
export function toMovePage(data: ApiMoveList | null, requested: number): MovePage {
  const source = data?.items
  const total = data?.total
  if (!data || source === undefined || typeof total !== 'number') throw unreadable()
  const rows = (Array.isArray(source) ? source : []).filter((row) => text(row?.id)).map(toRow)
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

const movePath = (id: string) => `/move-events/${encodeURIComponent(id)}`

const list = <T>(value: T[] | null | undefined): T[] => (Array.isArray(value) ? value : [])

const toReport = (report: ApiConditionReport) => ({
  kind: text(report?.kind),
  items: list(report?.items)
    .filter((row) => text(row?.area) && text(row?.item))
    .map((row) => ({
      area: text(row.area),
      item: text(row.item),
      condition: text(row.condition),
      notes: text(row.notes),
      photos: list(row.photo_file_ids).filter((id) => text(id)),
    })),
  signatures: list(report?.signatures).map((signature) => ({
    role: text(signature?.role),
    name: text(signature?.signatory_name),
    signedAt: date(signature?.signed_at),
  })),
})

export function toDetail(data: ApiMoveDetail | null): MoveDetail {
  if (!data || !text(data.id) || !text(data.status)) throw unreadable()
  return {
    ...toRow(data),
    leaseId: text(data.lease_id),
    reports: list(data.condition_reports).map(toReport),
    meters: list(data.meter_readings).map((entry, index) => ({
      id: text(entry?.id) || String(index),
      utility: text(entry?.utility),
      value: typeof entry?.value === 'number' ? entry.value : null,
      unit: text(entry?.unit),
      readAt: date(entry?.read_at),
    })),
    keys: list(data.key_custody).map((entry, index) => ({
      id: text(entry?.id) || String(index),
      label: text(entry?.label),
      // The server reads a missing count as 1.
      count: entry?.count || 1,
      action: text(entry?.action),
      occurredAt: date(entry?.occurred_at),
    })),
    startedAt: date(data.started_at),
    completedAt: date(data.completed_at),
    notes: text(data.notes),
  }
}

export const getMove = async (id: string, signal?: AbortSignal) =>
  toDetail(await api.get<ApiMoveDetail | null>(movePath(id), { signal }))

/** Moves the handover on (or cancels it). */
export const actOnMove = (id: string, action: MoveAction) =>
  api.patch<unknown>(movePath(id), { action })
