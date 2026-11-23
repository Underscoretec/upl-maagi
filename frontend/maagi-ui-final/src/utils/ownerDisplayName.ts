import type { Owner } from '@/types/owner'

/** Legal / display name: entity types use company_name; individuals use first + last (then company fallback). */
export function getOwnerDisplayName(owner: Owner | null | undefined): string {
  if (!owner) return ''
  if (['company', 'trust', 'partnership'].includes(owner.owner_type) && owner.company_name) {
    return owner.company_name
  }
  return `${owner.first_name || ''} ${owner.last_name || ''}`.trim() || owner.company_name || ''
}
