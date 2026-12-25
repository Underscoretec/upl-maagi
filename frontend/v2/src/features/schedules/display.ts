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

/** A run can be only "triggered": then there is no success rate to show. */
export const hasResults = (s: ApiSchedule) => s.successful_executions + s.failed_executions > 0

/** What may be done to a schedule in its state. */
export function allowedActions(s: ApiSchedule): ScheduleAction[] {
  if (s.status === 'active') return ['run', 'pause', 'delete']
  if (s.status === 'paused') return ['resume', 'delete']
  return ['delete']
}
