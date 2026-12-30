import type { BadgeVariants } from '@/components/ui/badge'
import { salutationCode } from '@/features/owners/display'

type Translate = (key: string) => string

const STATUS_VARIANTS: Record<string, BadgeVariants['variant']> = {
  scheduled: 'tag-warning',
  in_progress: 'tag-info',
  inspection_done: 'tag-info',
  completed: 'tag-success',
}

export const statusVariant = (status: string) => STATUS_VARIANTS[status] ?? 'muted'

/** The renter's name with their title, when both are known. */
export function renterName(t: Translate, row: { renter: string; salutation: string }) {
  if (!row.renter) return t('moves.unknownRenter')
  const code = salutationCode(row.salutation)
  return code ? `${t(`owners.salutations.${code}`)} ${row.renter}` : row.renter
}

/** A direction or status the app does not know is shown as sent. */
export function moveLabel(
  t: Translate,
  te: (key: string) => boolean,
  group: 'directions' | 'statuses',
  value: string,
) {
  return te(`moves.${group}.${value}`) ? t(`moves.${group}.${value}`) : value
}
