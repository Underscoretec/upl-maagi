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

/** Badge colour of a statement's normalised status (internal/shared/statements). */
export function statementStatusVariant(status: string) {
  switch (status) {
    case 'sent':
    case 'paid':
      return 'success' as const
    case 'finalized':
    case 'issued':
      return 'info' as const
    case 'pending_review':
    case 'reopened':
      return 'warning' as const
    case 'discarded':
    case 'cancelled':
      return 'destructive' as const
    default:
      return 'muted' as const // draft, superseded, anything new
  }
}

/** Badge colour of an expense's status (the design: paid green, pending yellow, approved blue, rejected red). */
export function expenseStatusVariant(status: string) {
  switch (status) {
    case 'paid':
      return 'tag-success' as const
    case 'pending_approval':
      return 'tag-warning' as const
    case 'approved':
      return 'tag-info' as const
    case 'rejected':
      return 'tag-danger' as const
    default:
      return 'muted' as const // draft, void, anything new
  }
}

/** Badge colour of an advance's status: recovered green, in recovery yellow, paid out blue, refused red. */
export function advanceStatusVariant(status: string) {
  switch (status) {
    case 'fully_recouped':
      return 'tag-success' as const
    case 'partially_recouped':
    case 'requested':
      return 'tag-warning' as const
    case 'approved':
    case 'disbursed':
      return 'tag-info' as const
    case 'rejected':
      return 'tag-danger' as const
    default:
      return 'muted' as const // written_off, anything new
  }
}

/** Badge colour of a disbursement's status: paid green, on its way blue, waiting yellow, stopped red. */
export function disbursementStatusVariant(status: string) {
  switch (status) {
    case 'confirmed':
      return 'tag-success' as const
    case 'deposited':
      return 'tag-info' as const
    case 'pending_signature':
      return 'tag-warning' as const
    case 'failed':
      return 'tag-danger' as const
    default:
      return 'muted' as const // draft, cancelled, anything new
  }
}

/** Badge colour of a recovery plan's status. */
export function recoveryPlanStatusVariant(status: string) {
  switch (status) {
    case 'completed':
      return 'tag-success' as const
    case 'approved':
      return 'tag-info' as const
    case 'requested':
      return 'tag-warning' as const
    case 'rejected':
      return 'tag-danger' as const
    default:
      return 'muted' as const // cancelled
  }
}

/** The title codes the API knows (language-neutral: the screen words them). */
export const SALUTATIONS = ['mr', 'mrs', 'miss', 'dr', 'me', 'pr'] as const

/** A known title code in lower case, or null (an unknown code is never shown). */
export function salutationCode(value: string | null | undefined): string | null {
  const code = value?.trim().toLowerCase()
  return code && (SALUTATIONS as readonly string[]).includes(code) ? code : null
}
