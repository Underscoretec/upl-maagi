import type { ApiCurrentAgency } from '@/features/agency/api'
import { isAcceptable, TEXT_LIMITS, type BrandValues } from './schema'

export type BrandSuggestions = Partial<Pick<BrandValues, keyof typeof TEXT_LIMITS>>

const text = (value: unknown) => (typeof value === 'string' ? value.trim() : '')

/**
 * What the agency profile can offer for the company fields that are empty. Only
 * values the form would accept: a suggestion must never block a save.
 */
export function profileSuggestions(agency: ApiCurrentAgency, saved: BrandValues): BrandSuggestions {
  const info = agency.company_info
  const address = info?.address
  const website = text(info?.website)
  const found: BrandSuggestions = {
    company_name: text(agency.name),
    company_email: text(info?.email),
    company_phone: text(info?.phone),
    company_website: website && !website.includes('://') ? `https://${website}` : website,
    // A country alone is not an address.
    company_address:
      text(address?.street) || text(address?.city)
        ? [
            address?.street,
            address?.district,
            address?.city,
            address?.postal_code,
            address?.country,
          ]
            .map(text)
            .filter(Boolean)
            .join(', ')
        : '',
    tax_id: text(info?.tax_id),
  }
  return Object.fromEntries(
    Object.entries(found).filter(([field, value]) => {
      const name = field as keyof BrandSuggestions
      return !saved[name] && value && isAcceptable(name, value)
    }),
  )
}
