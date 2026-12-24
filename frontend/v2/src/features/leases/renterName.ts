import type { ApiRenterOption } from './types'

/** The company's name, else the person's. */
export function renterName(r: ApiRenterOption): string {
  const person = [r.first_name, r.last_name].filter(Boolean).join(' ')
  return r.company_name || r.full_name || person || r.email || r.renter_code || ''
}
