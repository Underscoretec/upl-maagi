/**
 * My Work: GET /reporting/my-work and /reporting/my-work/items, and the task
 * writes. The API documents only a generic response, so the fields are the
 * backend's as seen on dev (2026-12-31).
 */

export const SCOPES = ['mine', 'all', 'unassigned'] as const
export type Scope = (typeof SCOPES)[number]

export interface AgendaEvent {
  title: string
  location?: string
  start_time?: string
  all_day?: boolean
}

export interface MyWork {
  agenda: AgendaEvent[]
  overdue: number
  due_today: number
  last_updated: string
}

export interface WorkItem {
  id: string
  /** task, maintenance or approval. */
  source: string
  work_type: string
  title: string
  subtitle?: string
  status: string
  /** low, medium, high or critical. */
  priority: string
  due_at?: string | null
  assignee_user_id?: string | null
  is_unassigned?: boolean
  /** A task: it can be acted on here. */
  editable?: boolean
  link_entity_type?: string
  link_entity_id?: string
  unit_label?: string
}

export interface WorkQueue {
  items: WorkItem[]
  /** All items of the scope, of which `items` holds the first. */
  total: number
  counts: { mine: number; agency: number; unassigned: number }
}

export const TASK_CATEGORIES = [
  'general',
  'maintenance',
  'owner_decision',
  'collection',
  'move_in_out',
  'dispute',
  'rental',
  'tax',
] as const

export const PRIORITIES = ['low', 'medium', 'high', 'critical'] as const

export interface NewTask {
  title: string
  category: (typeof TASK_CATEGORIES)[number]
  priority: (typeof PRIORITIES)[number]
  assignee_user_id?: string
  due_at?: string
  description?: string
}

export type TaskPatch =
  | { action: 'start' | 'complete' | 'cancel' }
  | { action: 'assign'; assignee_user_id: string }
  | { action: 'snooze'; snoozed_until: string }
  | { action: 'set_time_spent'; time_spent_minutes: number }
