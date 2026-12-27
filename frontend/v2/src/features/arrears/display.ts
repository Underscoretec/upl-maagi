import type { BadgeVariants } from '@/components/ui/badge'
import { titledName } from '@/features/payouts/display'
import type { ArrearsCase, PromiseStatus } from './types'

type Translate = (key: string, named?: Record<string, unknown>) => string
type Variant = NonNullable<BadgeVariants['variant']>

/** The old app's priority: over 60 days high, 31 to 60 medium, else low. */
export type Priority = 'high' | 'medium' | 'low'
export function priorityOf(days: number): Priority {
  if (days > 60) return 'high'
  if (days >= 31) return 'medium'
  return 'low'
}
export const PRIORITY_DOT: Record<Priority, string> = {
  high: 'bg-destructive',
  medium: 'bg-warning',
  low: 'bg-muted-foreground/40',
}

/** The days-overdue badge: red past 90 days, amber from 30, else quiet. */
export function agingVariant(days: number): Variant {
  if (days > 90) return 'destructive'
  if (days >= 30) return 'warning'
  return 'muted'
}

/** What to do next (old app): watch, remind, call, then escalate. */
export type NextAction = 'monitor' | 'remind' | 'call' | 'escalate'
export function nextActionOf(days: number): NextAction {
  if (days > 60) return 'escalate'
  if (days >= 31) return 'call'
  if (days >= 8) return 'remind'
  return 'monitor'
}

/** A promise still waiting for its date can be marked kept or cancelled. */
export const isOpenPromise = (status: string) => status === 'pending' || status === 'partially_kept'

export function promiseVariant(status: string): Variant {
  switch (status as PromiseStatus) {
    case 'kept':
      return 'success'
    case 'broken':
      return 'destructive'
    case 'partially_kept':
      return 'warning'
    case 'cancelled':
      return 'muted'
    default:
      return 'info'
  }
}

export function promiseStatusLabel(t: Translate, te: (key: string) => boolean, status: string) {
  const key = `arrears.promise.status.${status}`
  return te(key) ? t(key) : status
}

export function promiseChannelLabel(t: Translate, te: (key: string) => boolean, channel: string) {
  if (!channel) return ''
  const key = `arrears.promise.channels.${channel}`
  return te(key) ? t(key) : channel
}

/** "Mrs Aminata Koné", or a placeholder when the renter has no name. */
export function renterName(
  t: Translate,
  row: Pick<ArrearsCase, 'renter_name' | 'renter_salutation'>,
) {
  return titledName(t, row.renter_name, row.renter_salutation) || t('arrears.unknownRenter')
}

/** "Résidence Les Palmiers · A2 +1" when more of the renter's properties are overdue. */
export function propertyLabel(row: Pick<ArrearsCase, 'property_title' | 'property_count'>) {
  if (!row.property_title) return ''
  return row.property_count > 1
    ? `${row.property_title} +${row.property_count - 1}`
    : row.property_title
}

/** The share of renters in a bucket, rounded (0 when there are none). */
export const share = (count: number, total: number) =>
  total > 0 ? Math.round((count / total) * 100) : 0
