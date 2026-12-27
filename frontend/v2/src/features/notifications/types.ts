/**
 * Notification fields as the app uses them. The spec documents the responses
 * only as a generic object: these names are the ones the old app's renter
 * screen read from the real API (docs/NOTIFICATIONS_PLAN.md §2).
 */
export const PRIORITIES = ['low', 'normal', 'high', 'urgent'] as const
export type NotificationPriority = (typeof PRIORITIES)[number]

export interface Notification {
  id: string
  title: string
  message: string
  /** null: none, or a value this app does not know. */
  priority: NotificationPriority | null
  is_read: boolean
  /** '' when the API sent none. */
  created_at: string
  context_type: string | null
  context_id: string | null
  expires_at: string | null
}

export interface NotificationFilters {
  page: number
  pageSize: number
  unreadOnly: boolean
}
