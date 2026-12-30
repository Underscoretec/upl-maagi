import type { BadgeVariants } from '@/components/ui/badge'

const STATUS_VARIANT: Record<string, BadgeVariants['variant']> = {
  active: 'success',
  inactive: 'muted',
  suspended: 'warning',
  blacklisted: 'destructive',
}

export const vendorStatusVariant = (status: string) => STATUS_VARIANT[status] ?? 'outline'

/** A link only for a value that is plainly one address or number, so nothing is smuggled in. */
export const mailHref = (email?: string | null) =>
  email && /^[^\s@?&#%]+@[^\s@?&#%]+$/.test(email) ? `mailto:${email}` : undefined
export const phoneHref = (phone?: string | null) =>
  phone && /^\+?[\d\s().-]{3,}$/.test(phone) ? `tel:${phone.replace(/[^\d+]/g, '')}` : undefined
