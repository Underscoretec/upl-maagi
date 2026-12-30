import { api, ApiError } from '@/lib/api'

import {
  REQUEST_TABS,
  type ApiRequestDetail,
  type ApiRequestList,
  type ApiRequestRow,
  type ApproveRequestPayload,
  type RequestCounts,
  type RequestDetail,
  type RequestFilters,
  type RequestPage,
  type SimpleAction,
} from './types'

export const REQUESTS_PAGE_SIZE = 20
export const REQUEST_PAGE_SIZES = [10, 20, 50, 100] as const

export const requestKeys = {
  all: ['maintenance', 'request-list'] as const,
  list: (filters: RequestFilters) => [...requestKeys.all, filters] as const,
  counts: () => [...requestKeys.all, 'counts'] as const,
  detail: (id: string) => ['maintenance', 'request', id] as const,
  transitions: (id: string) => [...requestKeys.detail(id), 'transitions'] as const,
}

const text = (value: unknown) => (typeof value === 'string' ? value.trim() : '')

/** Not a date, or the API's empty one (year 1). */
const date = (value: unknown) => (new Date(text(value)).getUTCFullYear() > 1 ? text(value) : '')

const toRow = (row: ApiRequestRow) => ({
  id: text(row.id),
  title: text(row.title),
  property: text(row.property_name),
  unit: text(row.unit_number),
  requester: text(row.contact_info?.name),
  category: text(row.category),
  priority: text(row.priority),
  status: text(row.status),
  reportedAt: date(row.requested_at) || date(row.created_at),
})

const unreadable = () =>
  new ApiError(502, 'invalid_response', 'The maintenance requests cannot be read')

/** Read either shape. A list with rows none of which can be read is an error, not "no requests". */
export function toPage(data: ApiRequestList | null, requested: number): RequestPage {
  const source = data && ('requests' in data ? data.requests : data.items)
  const total = data?.total
  if (!data || source === undefined || typeof total !== 'number') throw unreadable()
  const rows = Array.isArray(source) ? source.filter((row) => text(row?.id)).map(toRow) : []
  if ((source !== null && !Array.isArray(source)) || (source?.length && !rows.length)) {
    throw unreadable()
  }
  const pageSize = data.limit || data.page_size || requested
  return {
    rows,
    total,
    pageSize,
    totalPages: Math.max(1, data.total_pages || Math.ceil(total / pageSize)),
  }
}

export async function listRequests(filters: RequestFilters, signal?: AbortSignal) {
  const data = await api.get<ApiRequestList | null>('/maintenance/requests', {
    query: {
      page: filters.page,
      // The server ignores `limit`.
      page_size: filters.pageSize,
      status: filters.status,
      priority: filters.priority,
      category: filters.category,
      search: filters.search,
      isEmergency: filters.emergency,
      isOverdue: filters.overdue,
      // Not filtered by the server yet: it is being added there.
      isUnassigned: filters.unassigned,
      // Newest first unless asked, as the old list did. The server sorts priority
      // and status alphabetically for now.
      sortBy: filters.sortBy ?? 'reportedDate',
      sortOrder: filters.ascending ? 'asc' : 'desc',
    },
    signal,
  })
  return toPage(data, filters.pageSize)
}

/** The most rows one call brings. */
const COUNT_BATCH = 100

/**
 * How many requests each tab holds, whatever the filters. No API gives these
 * counts: up to 100 requests, one call brings them all and they are counted
 * here; beyond that, each status is asked for its total.
 */
export async function countRequestsByTab(signal?: AbortSignal): Promise<RequestCounts> {
  const { rows, total } = await listRequests({ page: 1, pageSize: COUNT_BATCH }, signal)
  const complete = rows.length === total
  const counts = await Promise.all(
    REQUEST_TABS.map(async ({ id, status }) => {
      if (!status) return [id, total] as const
      if (complete) {
        const statuses = status.split(',')
        return [id, rows.filter((row) => statuses.includes(row.status)).length] as const
      }
      const page = await listRequests({ page: 1, pageSize: 1, status }, signal)
      return [id, page.total] as const
    }),
  )
  return Object.fromEntries(counts) as RequestCounts
}

const requestPath = (id: string) => `/maintenance/requests/${encodeURIComponent(id)}`

export const approveRequest = (id: string, payload: ApproveRequestPayload) =>
  api.patch<unknown>(requestPath(id), payload)

/** Approve takes no priority: a change is a second update. */
export const setRequestPriority = (id: string, priority: string) =>
  api.patch<unknown>(requestPath(id), { priority })

/** The status now, to explain why a change was refused. */
export async function getRequestStatus(id: string): Promise<string> {
  const data = await api.get<{ status?: unknown } | null>(requestPath(id))
  return text(data?.status)
}

const money = (value: ApiRequestDetail['estimated_cost']) =>
  typeof value?.amount === 'number' && value.currency
    ? { amount: value.amount, currency: value.currency }
    : null

export function toDetail(data: ApiRequestDetail | null): RequestDetail {
  if (!data || !text(data.id)) throw unreadable()
  const log = Array.isArray(data.communication_log) ? data.communication_log : []
  return {
    ...toRow(data),
    description: text(data.description),
    propertyId: text(data.property_id),
    unitId: text(data.unit_id),
    previousStatus: text(data.previous_status),
    location: text(data.location),
    accessInstructions: text(data.access_instructions),
    email: text(data.contact_info?.email),
    phone: text(data.contact_info?.phone),
    preferredDate: date(data.preferred_date),
    preferredTime: text(data.preferred_time_slot),
    updatedAt: date(data.updated_at),
    approvedAt: date(data.approved_at),
    completedAt: date(data.completed_at),
    estimatedCost: money(data.estimated_cost),
    actualCost: money(data.actual_cost),
    rejectionReason: text(data.rejection_reason),
    completionNotes: text(data.completion_notes),
    contractorId: text(data.assigned_to).replace(/^0{8}-0{4}-0{4}-0{4}-0{12}$/, ''),
    messages: log
      .map((entry) => ({
        subject: text(entry?.subject),
        message: text(entry?.message),
        sentAt: date(entry?.timestamp),
        method: text(entry?.method),
        internal: entry?.is_internal === true,
      }))
      .filter((entry) => entry.subject || entry.message)
      .reverse(),
  }
}

export const getRequest = async (id: string, signal?: AbortSignal) =>
  toDetail(await api.get<ApiRequestDetail | null>(requestPath(id), { signal }))

/** The changes the server allows from the request's status. */
export async function getTransitions(id: string, signal?: AbortSignal): Promise<string[]> {
  const data = await api.get<{ transitions?: unknown } | null>(`${requestPath(id)}/transitions`, {
    signal,
  })
  return Array.isArray(data?.transitions)
    ? data.transitions.filter((item): item is string => typeof item === 'string')
    : []
}

/**
 * One change of status. Reject and cancel are actions of the request itself;
 * the rest go to /transition.
 */
export function changeRequest(id: string, action: SimpleAction, reason: string, userId?: string) {
  if (action === 'reject') {
    return api.patch<unknown>(requestPath(id), { action, reason, rejected_by: userId })
  }
  if (action === 'cancel') return api.patch<unknown>(requestPath(id), { action, reason })
  return api.post<unknown>(`${requestPath(id)}/transition`, {
    action,
    ...(reason && { reason }),
  })
}

/**
 * The field is `assigned_to`. The old app sent `contractor_id`, which the server
 * accepts, marking the request assigned to nobody.
 */
export const assignRequest = (id: string, contractorId: string, notes: string, userId?: string) =>
  api.patch<unknown>(requestPath(id), {
    action: 'assign',
    assigned_to: contractorId,
    assigned_by: userId,
    notes: notes || undefined,
  })

export const completeRequest = (
  id: string,
  completionNotes: string,
  actualCost?: { amount: number; currency: string },
) =>
  api.patch<unknown>(requestPath(id), {
    action: 'complete',
    completion_notes: completionNotes,
    actual_cost: actualCost,
  })
