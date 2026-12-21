import type { BadgeVariants } from '@/components/ui/badge'
import type { ApiOwner } from './types'

/** Individuals by their name; companies, trusts, partnerships and joint tenancies by the entity's name. */
export function ownerDisplayName(owner: ApiOwner): string {
  const person = [owner.first_name, owner.last_name].filter(Boolean).join(' ')
  return (owner.owner_type === 'individual' ? person : owner.company_name || person) || owner.email
}

/** Two letters for the avatar: "Pierre Agbedjro" → PA, "KCRA Homes" → KH. */
export function initials(name: string): string {
  const letters = name
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((word) => word.charAt(0).toUpperCase())
  return letters.join('') || '?'
}

const STATUS_VARIANT: Record<string, BadgeVariants['variant']> = {
  active: 'success',
  pending: 'warning',
  inactive: 'muted',
}

export const statusVariant = (status: string) => STATUS_VARIANT[status] ?? 'muted'

const TYPE_VARIANT: Record<string, BadgeVariants['variant']> = {
  individual: 'success',
  joint_tenancy: 'violet',
  company: 'info',
  trust: 'info',
  partnership: 'info',
}

export const typeVariant = (ownerType: string) => TYPE_VARIANT[ownerType] ?? 'muted'

const VERIFICATION_VARIANT: Record<string, BadgeVariants['variant']> = {
  verified: 'success',
  pending: 'warning',
  rejected: 'destructive',
}

export const verificationVariant = (status: string) => VERIFICATION_VARIANT[status] ?? 'muted'

/**
 * The owner details page's tags (Badge `tag-*` variants): only what the design
 * colours is mapped (joint tenancy and company, verification pending); the rest keeps its
 * usual variant.
 */
export const detailTypeVariant = (ownerType: string): BadgeVariants['variant'] =>
  ownerType === 'joint_tenancy' || ownerType === 'company' ? 'tag-violet' : typeVariant(ownerType)

export const detailVerificationVariant = (status: string): BadgeVariants['variant'] =>
  status === 'pending' ? 'tag-warning' : verificationVariant(status)
