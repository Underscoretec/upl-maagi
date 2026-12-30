import type { BadgeVariants } from '@/components/ui/badge'
import { initialsOf } from '@/lib/initials'
import { formatMonth } from '@/lib/format'
import { isPersonOwner, type ApiAdvance, type ApiOwner } from './types'

/** People (individuals, sole proprietors) by their name; organisations by the entity's name. */
export function ownerDisplayName(owner: ApiOwner): string {
  const person = [owner.first_name, owner.last_name].filter(Boolean).join(' ')
  return (isPersonOwner(owner.owner_type) ? person : owner.company_name || person) || owner.email
}

/** Two letters for the avatar: "Pierre Agbedjro" → PA, "Iyer & Menon Associates" → IM. */
export const initials = (name: string) => initialsOf(name)

const STATUS_VARIANT: Record<string, BadgeVariants['variant']> = {
  active: 'success',
  pending: 'warning',
  inactive: 'muted',
}

export const statusVariant = (status: string) => STATUS_VARIANT[status] ?? 'muted'

const TYPE_VARIANT: Record<string, BadgeVariants['variant']> = {
  individual: 'success',
  individual_enterprise: 'success',
  joint_tenancy: 'violet',
  succession: 'violet',
  company: 'info',
  nonprofit: 'info',
  public_body: 'info',
  other_organization: 'info',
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

/** Badge colour of an advance's status: recovered (all or part) green, paid out yellow, waiting blue, refused red. */
export function advanceStatusVariant(status: string) {
  switch (status) {
    case 'fully_recouped':
    case 'partially_recouped':
      return 'tag-success' as const
    case 'disbursed':
      return 'tag-warning' as const
    case 'requested':
    case 'approved':
      return 'tag-info' as const
    case 'rejected':
      return 'tag-danger' as const
    default:
      return 'muted' as const // written_off, anything new
  }
}

type Translate = (key: string, named?: Record<string, unknown>) => string

/** The reason as written; for a tax payment's shortfall, its sentence in the reader's language. */
export const advanceReason = (t: Translate, advance: Pick<ApiAdvance, 'reason' | 'source'>) =>
  advance.source === 'tax_payment' ? t('owners.advances.taxPaymentReason') : advance.reason

/** When rent starts paying an advance back, or that it already has. */
export function advanceRecovery(
  t: Translate,
  locale: string,
  advance: Pick<ApiAdvance, 'status' | 'recovery_start'>,
): string {
  if (advance.status === 'fully_recouped') return t('owners.advances.recovery.done')
  if (advance.status === 'rejected' || advance.status === 'written_off') return '—'
  const month = advance.recovery_start ? formatMonth(advance.recovery_start, locale) : ''
  return month
    ? t('owners.advances.recovery.from', { month })
    : t('owners.advances.recovery.nextSettlement')
}

/** This month and the 23 after it (YYYY-MM): when recovering can start. */
export function comingMonths(now = new Date()): string[] {
  return Array.from({ length: 24 }, (_, i) => {
    const day = new Date(now.getFullYear(), now.getMonth() + i, 1)
    return `${day.getFullYear()}-${String(day.getMonth() + 1).padStart(2, '0')}`
  })
}

/** Paid out at some point, so rent recovers it (or did). */
export const isAdvancePaidOut = (status: string) =>
  ['disbursed', 'partially_recouped', 'fully_recouped', 'written_off'].includes(status)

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
