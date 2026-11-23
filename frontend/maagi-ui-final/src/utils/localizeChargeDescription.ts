import i18next from 'i18next'

/**
 * Localize a charge / line-item description that arrives in English from the
 * backend.
 *
 * The Go backend has no i18n layer for invoice / receipt / breakdown text yet,
 * so descriptions like "Rent for May 2026", "Security deposit", "Late fee",
 * and "Utilities" come back hard-coded in English regardless of the user's
 * locale. We can't change the backend strings, but we have enough context
 * (an optional `category` tag and/or pattern matching) to rebuild a localized
 * version client-side.
 *
 * This helper has two paths:
 *
 *  1) Structured: when caller has a `category` ("rent" / "deposit" / "fee" /
 *     "utility") and a reference date, re-render the period in the user's
 *     locale (e.g. "Loyer de mai 2026" in French).
 *
 *  2) Pattern fallback: when only the description string is available (no
 *     category, no date), parse known English shapes — "Rent for {Month}
 *     {YYYY}", "Security deposit", "Late fee", "Utilities" — and translate
 *     them. Falls back to the raw description if nothing matches, so we
 *     never blank out a line we don't recognize.
 *
 * Use this anywhere the UI displays a backend-built charge description:
 * lease detail breakdown accordion, invoice line items, receipt details, etc.
 */

export interface ChargeDescriptionContext {
  /** Original backend-built description, e.g. "Rent for May 2026". */
  description: string
  /** Optional category tag from the backend, e.g. "rent" / "deposit" / "fee". */
  category?: string
  /** Optional reference date (payment.due_date or invoice.invoice_date) used
   *  to rebuild the period when category is "rent". */
  referenceDate?: string | Date | null
}

const ENGLISH_MONTH_INDEX: Record<string, number> = {
  jan: 0, january: 0,
  feb: 1, february: 1,
  mar: 2, march: 2,
  apr: 3, april: 3,
  may: 4,
  jun: 5, june: 5,
  jul: 6, july: 6,
  aug: 7, august: 7,
  sep: 8, sept: 8, september: 8,
  oct: 9, october: 9,
  nov: 10, november: 10,
  dec: 11, december: 11,
}

function currentLocaleTag(): string {
  return (i18next.language || 'en').toLowerCase().startsWith('fr') ? 'fr-FR' : 'en-US'
}

function formatMonthYear(date: Date): string {
  return date.toLocaleDateString(currentLocaleTag(), { month: 'long', year: 'numeric' })
}

function tx(key: string, fallback: string, vars?: Record<string, unknown>): string {
  const result = i18next.t(key, { defaultValue: fallback, ...(vars ?? {}) })
  return typeof result === 'string' ? result : fallback
}

/** Localize a single charge description. */
export function localizeChargeDescription(ctx: ChargeDescriptionContext): string {
  const cat = (ctx.category || '').toLowerCase()
  const ref = ctx.referenceDate
    ? (ctx.referenceDate instanceof Date ? ctx.referenceDate : new Date(ctx.referenceDate))
    : null
  const validRef = !!ref && !Number.isNaN(ref.getTime())

  // 1) Structured path
  if (cat === 'rent' && validRef) {
    const period = formatMonthYear(ref!)
    return tx('leases.payments.rentForPeriod', `Rent for ${period}`, { period })
  }
  if (cat === 'deposit') return tx('leases.payments.securityDeposit', 'Security deposit')
  if (cat === 'fee') return tx('leases.payments.lateFee', 'Late fee')
  if (cat === 'utilities' || cat === 'utility') return tx('leases.payments.utilities', 'Utilities')

  // 2) Pattern fallback
  const desc = (ctx.description || '').trim()
  const rentMatch = desc.match(/^rent\s+for\s+([a-zéûôî]+)\.?\s+(\d{4})$/i)
  if (rentMatch) {
    const monthKey = rentMatch[1]!.toLowerCase()
    const yearStr = rentMatch[2]!
    const monthIdx = ENGLISH_MONTH_INDEX[monthKey]
    if (monthIdx != null) {
      const built = new Date(Number(yearStr), monthIdx, 1)
      const period = formatMonthYear(built)
      return tx('leases.payments.rentForPeriod', `Rent for ${period}`, { period })
    }
  }

  // "Unpaid balance Feb 2026 - May 2026" — arrears line spanning a range.
  const unpaidRange = desc.match(/^unpaid\s+balance\s+([a-zéûôî]+)\.?\s+(\d{4})\s*[-–—]\s*([a-zéûôî]+)\.?\s+(\d{4})$/i)
  if (unpaidRange) {
    const fromIdx = ENGLISH_MONTH_INDEX[unpaidRange[1]!.toLowerCase()]
    const toIdx = ENGLISH_MONTH_INDEX[unpaidRange[3]!.toLowerCase()]
    if (fromIdx != null && toIdx != null) {
      const fromPeriod = formatMonthYear(new Date(Number(unpaidRange[2]!), fromIdx, 1))
      const toPeriod = formatMonthYear(new Date(Number(unpaidRange[4]!), toIdx, 1))
      return tx('leases.payments.unpaidBalanceRange', `Unpaid balance ${fromPeriod} - ${toPeriod}`, {
        from: fromPeriod,
        to: toPeriod,
      })
    }
  }

  // "Unpaid balance May 2026" — single month.
  const unpaidSingle = desc.match(/^unpaid\s+balance\s+([a-zéûôî]+)\.?\s+(\d{4})$/i)
  if (unpaidSingle) {
    const idx = ENGLISH_MONTH_INDEX[unpaidSingle[1]!.toLowerCase()]
    if (idx != null) {
      const period = formatMonthYear(new Date(Number(unpaidSingle[2]!), idx, 1))
      return tx('leases.payments.unpaidBalance', `Unpaid balance ${period}`, { period })
    }
  }

  if (/^security\s*deposit$/i.test(desc)) return tx('leases.payments.securityDeposit', 'Security deposit')
  if (/^late\s*fee$/i.test(desc)) return tx('leases.payments.lateFee', 'Late fee')
  if (/^utilities?$/i.test(desc)) return tx('leases.payments.utilities', 'Utilities')

  return ctx.description
}
