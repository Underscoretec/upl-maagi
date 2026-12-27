import { api, ApiError, type Paginated } from '@/lib/api'
import { toPreferences, type NotificationPreferences } from './preferences'
import { PRIORITIES, type Notification, type NotificationFilters } from './types'

export const NOTIFICATIONS_PAGE_SIZE = 20
/** How many the bell's popover shows. */
export const LATEST_SIZE = 5

export const notificationKeys = {
  all: ['notifications'] as const,
  lists: () => [...notificationKeys.all, 'list'] as const,
  list: (filters: NotificationFilters) => [...notificationKeys.lists(), filters] as const,
  unreadCount: () => [...notificationKeys.all, 'unread-count'] as const,
  preferences: () => [...notificationKeys.all, 'preferences'] as const,
}

type Raw = Record<string, unknown>

const isObject = (value: unknown): value is Raw =>
  typeof value === 'object' && value !== null && !Array.isArray(value)
const text = (value: unknown) => (typeof value === 'string' ? value.trim() : '')
const count = (value: unknown) =>
  typeof value === 'number' && Number.isFinite(value) && value >= 0 ? Math.floor(value) : null

/** A response of the wrong shape is an error to show, never an empty inbox. */
const unexpected = () => new ApiError(200, 'unexpected_response', 'Unexpected response')

/** One item, or null when it has no id (nothing could be done with it). */
export function toNotification(raw: unknown): Notification | null {
  if (!isObject(raw) || !text(raw.id)) return null
  const priority = text(raw.priority).toLowerCase()
  return {
    id: text(raw.id),
    title: text(raw.title),
    message: text(raw.message) || text(raw.content),
    priority: PRIORITIES.find((p) => p === priority) ?? null,
    is_read: raw.is_read === true || text(raw.read_at) !== '' || raw.status === 'read',
    created_at: text(raw.created_at),
    context_type: text(raw.context_type) || null,
    context_id: text(raw.context_id) || null,
    expires_at: text(raw.expires_at) || null,
  }
}

export async function listNotifications(
  filters: NotificationFilters,
  signal?: AbortSignal,
): Promise<Paginated<Notification>> {
  const data = await api.get<unknown>('/notifications', {
    query: {
      page: filters.page,
      page_size: filters.pageSize,
      unread_only: filters.unreadOnly || undefined,
    },
    signal,
  })
  if (!isObject(data)) throw unexpected()
  // The standard page has `items`; the older shape names the list. null = empty.
  const key = 'items' in data ? 'items' : 'notifications'
  const rows = data[key]
  if (!(key in data) || (rows !== null && !Array.isArray(rows))) throw unexpected()

  const items = (rows ?? []).map(toNotification).filter((n) => n !== null)
  const total = count(data.total) ?? items.length
  return {
    items,
    total,
    page: filters.page,
    pageSize: filters.pageSize,
    totalPages: count(data.total_pages) ?? Math.ceil(total / filters.pageSize),
  }
}

export async function getUnreadCount(signal?: AbortSignal): Promise<number> {
  const data = await api.get<unknown>('/notifications/unread-count', { signal })
  const unread = isObject(data) ? count(data.unread_count ?? data.count) : null
  if (unread === null) throw unexpected()
  return unread
}

export function markRead(id: string) {
  return api.put<unknown>(`/notifications/${encodeURIComponent(id)}/read`, {})
}

/** An empty list means "all of mine", as the old renter screen sent it (to be confirmed). */
export function markAllRead() {
  return api.put<unknown>('/notifications/bulk-read', { notification_ids: [] })
}

export async function getPreferences(signal?: AbortSignal): Promise<NotificationPreferences> {
  const data = await api.get<unknown>('/notifications/preferences', { signal })
  if (!isObject(data)) throw unexpected()
  return toPreferences(data)
}

/** The whole set goes back, so a field the form does not show is not reset. */
export function savePreferences(fields: Record<string, unknown>) {
  return api.put<unknown>('/notifications/preferences', fields)
}

export function resetPreferences() {
  return api.post<unknown>('/notifications/preferences/reset')
}
