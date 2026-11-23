import Fuse from 'fuse.js'
import type { Owner } from '@/types/owner'

/** Max owners to fetch for client-side search (backend is read-only, no search param). */
export const OWNER_SEARCH_FETCH_LIMIT = 500

/**
 * Fuzzy-search a list of owners by name, company, email, phone.
 * Uses Fuse.js (Bitap-based) for typo-tolerant, ranked results.
 */
export function fuzzySearchOwners(owners: Owner[], query: string): Owner[] {
  const q = query.trim()
  if (!q) return owners

  const fuse = new Fuse(owners, {
    keys: [
      { name: 'first_name', weight: 0.2 },
      { name: 'last_name', weight: 0.2 },
      { name: 'company_name', weight: 0.2 },
      { name: 'owner_code', weight: 0.2 },
      { name: 'email', weight: 0.15 },
      { name: 'phone', weight: 0.05 },
    ],
    threshold: 0.4,
    ignoreLocation: true,
    minMatchCharLength: 1,
  })

  const results = fuse.search(q)
  return results.map((r) => r.item)
}
