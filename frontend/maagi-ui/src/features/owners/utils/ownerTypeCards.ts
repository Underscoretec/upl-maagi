import type { PartyCategoryOption } from '@/composables/usePartyCategories'
import { CARD_CATEGORIES } from './ownerWizard'

export interface CategorySplit {
  /** The platform categories shown as cards, in card order. */
  cards: PartyCategoryOption[]
  /** Every other offered category, in the country pack's order (the "More types" menu). */
  more: PartyCategoryOption[]
}

/**
 * Splits the categories the country pack offers: individual, sole proprietor and company become cards,
 * all the others go to the menu. A card whose category the pack does not offer is not shown.
 */
export function splitCategoryOptions(options: PartyCategoryOption[]): CategorySplit {
  const cardCodes = new Set<string>(CARD_CATEGORIES)
  const cards = CARD_CATEGORIES.map((code) => options.find((o) => o.value === code)).filter(
    (o): o is PartyCategoryOption => !!o,
  )
  const more = options.filter((o) => !cardCodes.has(o.value))
  return { cards, more }
}
