import type { BadgeVariants } from '@/components/ui/badge'
import type { ScheduleAction } from './api'
import { presetOf } from './cron'
import type { ApiSchedule, ApiScheduleDefinition } from './types'

type Translate = (key: string) => string
type Exists = (key: string) => boolean

/** A translated name, else the server's own word made readable. */
export function label(t: Translate, te: Exists, group: string, value: string, fallback?: string) {
  const key = `schedules.${group}.${value}`
  if (te(key)) return t(key)
  return fallback || value.replace(/_/g, ' ')
}

export function typeLabel(t: Translate, te: Exists, definition: ApiScheduleDefinition | undefined) {
  if (!definition) return t('schedules.unknownType')
  return label(t, te, 'types', definition.schedule_type, definition.name)
}

export function frequencyLabel(t: Translate, cron: string): string {
  if (!cron) return t('schedules.frequency.once')
  const preset = presetOf(cron)
  return preset ? t(`schedules.frequency.${preset}`) : cron
}

const STATUS_VARIANTS: Record<string, BadgeVariants['variant']> = {
  active: 'success',
  paused: 'warning',
  completed: 'info',
  cancelled: 'muted',
  failed: 'destructive',
  processing: 'info',
  triggered: 'muted',
}
export const statusVariant = (status: string) => STATUS_VARIANTS[status] ?? 'muted'

export const isEditable = (s: ApiSchedule) => s.status === 'active' || s.status === 'paused'

const runs = (value: unknown) =>
  typeof value === 'number' && Number.isFinite(value) && value > 0 ? Math.floor(value) : 0

/**
 * The success rate in percent, or null when there is none to show. It is the
 * server's own figure, 0 included (a run that stays "triggered" counts in the
 * total but never as a success). A schedule that never ran has no rate.
 */
export function successRate(s: ApiSchedule): number | null {
  const succeeded = runs(s.successful_executions)
  const finished = succeeded + runs(s.failed_executions)
  if (runs(s.total_executions) === 0 && finished === 0) return null
  const rate = s.success_rate
  if (typeof rate === 'number' && Number.isFinite(rate) && rate >= 0 && rate <= 100) return rate
  // Missing or impossible: the counts may still say it.
  return finished === 0 ? null : (succeeded / finished) * 100
}

/** A count as the server sent it; 0 when it sent none. */
export const runCount = runs

/** What may be done to a schedule in its state. */
export function allowedActions(s: ApiSchedule): ScheduleAction[] {
  if (s.status === 'active') return ['run', 'pause', 'delete']
  if (s.status === 'paused') return ['resume', 'delete']
  return ['delete']
}
