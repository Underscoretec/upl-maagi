// Shared owner/renter party categories. One vocabulary for both sides.

export const PARTY_CATEGORIES = [
  'individual',
  'individual_enterprise',
  'company',
  'nonprofit',
  'public_body',
  'other_organization',
] as const

export type PartyCategory = (typeof PARTY_CATEGORIES)[number]

/** Organisation categories an owner may still STORE but that are not offered for new owners. */
export const OWNER_LEGACY_CATEGORIES = ['trust', 'partnership', 'joint_tenancy'] as const

const ALIASES: Record<string, string> = {
  association: 'nonprofit',
  government: 'public_body',
  corporate: 'company',
}

const NATURAL_PERSON = new Set<string>(['individual', 'individual_enterprise'])
const ORGANIZATION = new Set<string>([
  'company',
  'nonprofit',
  'public_body',
  'other_organization',
  'succession',
  ...OWNER_LEGACY_CATEGORIES,
])

export function normalizePartyCategory(code?: string | null): string {
  const c = (code ?? '').trim()
  if (!c) return 'individual'
  return ALIASES[c] ?? c
}

export function isNaturalPersonCategory(code?: string | null): boolean {
  return NATURAL_PERSON.has(normalizePartyCategory(code))
}

export function isOrganizationCategory(code?: string | null): boolean {
  return ORGANIZATION.has(normalizePartyCategory(code))
}

export function partyCategoryLabelKey(code?: string | null): string {
  return `party_categories.${normalizePartyCategory(code)}`
}
