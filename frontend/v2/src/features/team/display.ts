import type { BadgeVariants } from '@/components/ui/badge'

const VARIANTS: Record<string, BadgeVariants['variant']> = {
  active: 'success',
  pending: 'warning',
  invited: 'info',
  inactive: 'muted',
  suspended: 'destructive',
}

export const memberStatusVariant = (status: string) => VARIANTS[status] ?? 'muted'

/** Our name for the role, else the API's, else the slug in words. */
export function roleLabel(
  t: (key: string) => string,
  te: (key: string) => boolean,
  role: { slug: string; name?: string },
): string {
  if (te(`team.roles.${role.slug}`)) return t(`team.roles.${role.slug}`)
  return (
    role.name || role.slug.replace(/_/g, ' ').replace(/\b\w/g, (letter) => letter.toUpperCase())
  )
}

export function statusLabel(
  t: (key: string) => string,
  te: (key: string) => boolean,
  status: string,
): string {
  return te(`team.statuses.${status}`) ? t(`team.statuses.${status}`) : status
}
