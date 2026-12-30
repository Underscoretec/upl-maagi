import type { BadgeVariants } from '@/components/ui/badge'

type Variant = NonNullable<BadgeVariants['variant']>

const PRIORITY: Record<string, Variant> = {
  low: 'tag-success',
  medium: 'tag-info',
  high: 'tag-warning',
  emergency: 'tag-danger',
}

const STATUS: Record<string, Variant> = {
  submitted: 'tag-info',
  reviewing: 'tag-violet',
  assessing: 'tag-violet',
  approved: 'tag-success',
  assigned: 'tag-violet',
  scheduled: 'tag-info',
  in_progress: 'tag-warning',
  on_hold: 'muted',
  completed: 'tag-success',
  follow_up: 'tag-warning',
  rejected: 'tag-danger',
  cancelled: 'muted',
}

export const priorityVariant = (priority: string): Variant => PRIORITY[priority] ?? 'muted'
export const statusVariant = (status: string): Variant => STATUS[status] ?? 'muted'

/** The usual path of a request. */
export const REQUEST_PATH = [
  'submitted',
  'reviewing',
  'assessing',
  'approved',
  'assigned',
  'in_progress',
  'completed',
] as const

/** How far along the path; -1 for a request that left it (rejected, cancelled). */
export function pathIndex(status: string, previous: string): number {
  const at = status === 'on_hold' ? previous : status
  const same: Record<string, string> = { scheduled: 'assigned', follow_up: 'completed' }
  return (REQUEST_PATH as readonly string[]).indexOf(same[at] ?? at)
}

/** Nothing more is done to these, even where the server still lists actions. */
export const isClosed = (status: string) => status === 'rejected' || status === 'cancelled'
