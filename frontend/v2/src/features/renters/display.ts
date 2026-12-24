import type { BadgeVariants } from '@/components/ui/badge'
import { isPersonType, partyType, type ApiRenter } from './types'

type Translate = (key: string) => string

/** Companies, associations and public bodies by their name; people by theirs. */
export function renterDisplayName(renter: ApiRenter): string {
  const person = [renter.first_name, renter.last_name].filter(Boolean).join(' ')
  const name = isPersonType(renter.renter_type)
    ? person
    : renter.company_name || renter.contact_person_name
  return name || renter.full_name || person || renter.email || renter.renter_code || ''
}

/** A label from renters.<group>, or the raw value for one the app does not know yet. */
export function renterEnumLabel(
  t: Translate,
  te: (key: string) => boolean,
  group: 'statuses' | 'types' | 'verification' | 'invitation' | 'idTypes' | 'employmentTypes',
  value: string,
) {
  const key = `renters.${group}.${group === 'types' ? partyType(value) : value}`
  return te(key) ? t(key) : value
}

type Variant = BadgeVariants['variant']

const STATUS: Record<string, Variant> = {
  upcoming: 'info',
  active: 'success',
  former: 'muted',
  inactive: 'muted',
  suspended: 'warning',
  blacklisted: 'destructive',
}
const VERIFICATION: Record<string, Variant> = {
  verified: 'success',
  pending: 'warning',
  incomplete: 'warning',
  rejected: 'destructive',
  expired: 'destructive',
}
const INVITATION: Record<string, Variant> = {
  accepted: 'success',
  pending: 'info',
  expired: 'warning',
}

export const renterStatusVariant = (status: string) => STATUS[status] ?? 'muted'
export const renterVerificationVariant = (status: string) => VERIFICATION[status] ?? 'muted'
export const renterInvitationVariant = (status: string) => INVITATION[status] ?? 'muted'
