import { ref } from 'vue'
import { withSalutation } from '@/utils/salutation'
import { isNaturalPersonCategory } from '@/utils/partyCategory'

/**
 * How a renter, owner or prospect is named on screen. One rule everywhere:
 * a person is named with their title ("Mme Affoué Kouamé"); a company by its
 * name alone, its title being its contact's ("M. Kouassi", on the contact line).
 *
 * Reads the API's snake_case objects and the screens' camelCase ones.
 */
export interface PartyLike {
  salutation?: string | null
  first_name?: string | null
  last_name?: string | null
  firstName?: string | null
  lastName?: string | null
  company_name?: string | null
  companyName?: string | null
  renter_type?: string | null
  renterType?: string | null
  owner_type?: string | null
  ownerType?: string | null
  /** A name already put together, used when there are no name parts. */
  name?: string | null
  full_name?: string | null
  fullName?: string | null
}

/**
 * Whether names are shown with their title. The agency's choice (setting
 * "Show titles before names"); on until its value is known.
 */
export const partyTitlesShown = ref(true)

export function setPartyTitlesShown(shown: boolean): void {
  partyTitlesShown.value = shown
}

type Translate = (key: string) => string

/** True for a company, a trust or any party that is not one person. */
export function isCompanyParty(p: PartyLike): boolean {
  const type = (p.renter_type ?? p.renterType ?? p.owner_type ?? p.ownerType ?? '').toLowerCase()
  if (type) return !isNaturalPersonCategory(type)
  return !!(p.company_name ?? p.companyName)?.trim()
}

/** The party's name without a title: the company's name, or the person's first and last names. */
export function partyName(p: PartyLike | null | undefined): string {
  if (!p) return ''
  const company = (p.company_name ?? p.companyName ?? '').trim()
  if (isCompanyParty(p) && company) return company
  const person = [p.first_name ?? p.firstName, p.last_name ?? p.lastName].filter(Boolean).join(' ').trim()
  return person || company || (p.full_name ?? p.fullName ?? p.name ?? '').trim()
}

/** The party's name as shown: a person's with their title, a company's alone. */
export function titledPartyName(p: PartyLike | null | undefined, t: Translate): string {
  if (!p) return ''
  const name = partyName(p)
  return isCompanyParty(p) || !partyTitlesShown.value ? name : withSalutation(p.salutation, name, t)
}

/**
 * A name the API put together, with the title it sends beside it
 * (owner_name + owner_salutation). The API sends no title for a company.
 */
export function titledName(name: string | null | undefined, salutation: string | null | undefined, t: Translate): string {
  const bare = (name ?? '').trim()
  return partyTitlesShown.value ? withSalutation(salutation, bare, t) : bare
}
