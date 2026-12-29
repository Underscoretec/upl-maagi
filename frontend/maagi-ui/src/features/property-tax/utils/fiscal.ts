/**
 * Pure helpers for the fiscal side of property tax: taxpayer classification,
 * declaration fee policy, the declaration fees report and the tax rates view.
 * No Vue, no network: everything here is unit tested.
 */

/** A code of the country's taxpayer categories (country pack). */
export type TaxpayerType = string

/** A subcategory of a taxpayer category (for Côte d'Ivoire, a large or medium enterprise's sector). */
export interface TaxpayerSubcategory {
  code: string
  labels?: Record<string, string> | null
  /** What the subcategory is, per language ("Rents out properties"). */
  descriptions?: Record<string, string> | null
  declaration_category?: string
  /** Legal forms the subcategory is for (Côte d'Ivoire: the SCI kinds need the legal form sci); empty = any. */
  legal_forms?: string[] | null
}

/** One of the country's taxpayer categories, as the rule set of a year lists them. */
export interface TaxpayerCategory {
  code: string
  labels?: Record<string, string> | null
  legal_identities?: string[] | null
  subcategories?: TaxpayerSubcategory[] | null
  declaration_category?: string
  instalment_category?: string
}

/** A label from the pack in the user's language, else English, else the fallback. */
export function packLabel(labels: Record<string, string> | null | undefined, locale: string, fallback: string): string {
  const lang = (locale || '').toLowerCase().split('-')[0]
  return labels?.[lang] || labels?.en || fallback
}

/**
 * The taxpayer categories in force in a year: those of that year's rule set, else of the newest earlier
 * one, else of the oldest.
 */
export function categoriesInForce(
  sets: Array<{ fiscal_year: number; taxpayer_categories?: TaxpayerCategory[] | null }> | null | undefined,
  year: number
): TaxpayerCategory[] {
  const withCategories = [...(sets ?? [])]
    .filter((s) => (s.taxpayer_categories ?? []).length > 0)
    .sort((a, b) => b.fiscal_year - a.fiscal_year)
  const match = withCategories.find((s) => s.fiscal_year <= year) ?? withCategories[withCategories.length - 1]
  return match?.taxpayer_categories ?? []
}

/**
 * The name of a declaration window or instalment split category, from the pack's taxpayer categories: the
 * category of that code, else the subcategories that file in it with their categories ("Large enterprise /
 * Medium enterprise - Industrial"), else the code.
 */
export function calendarCategoryLabel(categories: TaxpayerCategory[], code: string, locale: string): string {
  const own = categories.find((c) => c.code === code)
  if (own) return packLabel(own.labels, locale, code)
  const parents: string[] = []
  let sub = ''
  for (const c of categories) {
    const s = (c.subcategories ?? []).find((x) => x.declaration_category === code)
    if (s) {
      parents.push(packLabel(c.labels, locale, c.code))
      sub = sub || packLabel(s.labels, locale, s.code)
    }
  }
  return parents.length > 0 ? `${parents.join(' / ')} - ${sub}` : code
}

/** The subcategories of a category (empty when it has none or is unknown). */
export function subcategoriesOf(categories: TaxpayerCategory[], code: string | null | undefined): TaxpayerSubcategory[] {
  return categories.find((c) => c.code === code)?.subcategories ?? []
}

export type FeePolicyKind = 'scale' | 'discount' | 'waived'
/** Owner-level choice: a policy, or `inherit` to follow the agency default. */
export type FeePolicyChoice = FeePolicyKind | 'inherit'
export const FEE_POLICY_CHOICES: readonly FeePolicyChoice[] = ['inherit', 'scale', 'discount', 'waived']

export interface Money {
  amount: number
  currency: string
}

/** Basis points to a percentage number (1100 -> 11, 20 -> 0.2). */
export function bpsToPercent(bps: number | null | undefined): number {
  if (bps == null || Number.isNaN(bps)) return 0
  return Math.round(bps) / 100
}

/** Basis points to a display string such as "11 %" (comma or dot per locale). */
export function formatPercentFromBps(bps: number | null | undefined, locale = 'en'): string {
  return `${new Intl.NumberFormat(locale, { maximumFractionDigits: 2 }).format(bpsToPercent(bps))} %`
}

// ---------------------------------------------------------------------------
// Errors
// ---------------------------------------------------------------------------

const FISCAL_ERROR_KEYS: Record<string, string> = {
  'tax.classification.incompatible_with_legal_identity': 'incompatibleWithLegalIdentity',
  'tax.classification.enterprise_asset_requires_enterprise_taxpayer': 'enterpriseAssetNeedsEnterprise',
  'tax.classification.personal_asset_requires_individual_taxpayer': 'personalAssetNeedsIndividual',
  'tax.taxpayer.invalid_type': 'invalidTaxpayerType',
  'tax.taxpayer.invalid_subcategory': 'invalidSubcategory',
  'tax.taxpayer.subcategory_legal_form': 'subcategoryLegalForm',
  'tax.declaration_fee.invalid_policy': 'invalidFeePolicy',
  'tax.declaration_fee.invalid_discount_percent': 'invalidDiscountPercent',
  'tax.declaration_fee.policy_not_allowed': 'feePolicyNotAllowed',
  'tax.rule_set.not_found': 'ratesNotFound',
  'tax.rule_set.no_fee_scale': 'noFeeScale',
  'tax.country_unknown': 'countryUnknown'
}

/** Pull the API error code out of a thrown value (API error object or raw axios error). */
export function errorCodeOf(err: unknown): string | undefined {
  const e = err as { code?: unknown; response?: { data?: { code?: unknown } } } | null | undefined
  const fromResponse = e?.response?.data?.code
  if (typeof fromResponse === 'string') return fromResponse
  return typeof e?.code === 'string' ? e.code : undefined
}

/**
 * Translation key (under the `tax.fiscal.errors` namespace) for a thrown error.
 * Known codes map to a specific sentence; everything else gets the generic one,
 * so a code or backend message is never shown to the user.
 */
export function fiscalErrorKey(err: unknown): string {
  const code = errorCodeOf(err)
  const key = code ? FISCAL_ERROR_KEYS[code] : undefined
  return `tax.fiscal.errors.${key ?? 'generic'}`
}

// ---------------------------------------------------------------------------
// Declaration fees report
// ---------------------------------------------------------------------------

export interface FeeAmounts {
  excl_vat?: Money | null
  vat?: Money | null
  incl_vat?: Money | null
}

export interface FeePolicy {
  kind: FeePolicyKind
  discount_percent: number
  source: string
}

export interface FeeProperty {
  property_id: string
  property_title?: string | null
  property_code?: string | null
  annual_rental_value?: Money | null
  scale_fee?: FeeAmounts | null
  charged_fee?: FeeAmounts | null
  forgone?: FeeAmounts | null
}

export interface FeeTotals {
  annual_rental_value?: Money | null
  scale_fee?: FeeAmounts | null
  charged_fee?: FeeAmounts | null
  forgone?: FeeAmounts | null
}

export interface FeeOwner {
  owner_id: string
  owner_name: string
  /** Title code of an individual owner; empty for a company. */
  owner_salutation?: string | null
  owner_code?: string | null
  /** active, inactive or suspended. */
  owner_status?: string | null
  policy?: FeePolicy | null
  properties?: FeeProperty[] | null
  totals?: FeeTotals | null
}

export interface DeclarationFeesReport {
  fiscal_year: number
  rule_set_id?: string
  verification_status?: string
  unverified_rates?: boolean
  projection?: boolean
  currency: string
  rental_value_source?: string
  /** One page of owners, most forgone first. */
  owners?: FeeOwner[] | null
  /** Totals and counts cover every owner, not just the page. */
  totals?: FeeTotals | null
  owner_count?: number
  property_count?: number
  owners_with_forgone?: number
  /** Inactive owners with rent in the year, whatever the status filter. */
  inactive_owner_count?: number
  /** Owners the filter keeps, and where this page sits among them. */
  total?: number
  page?: number
  page_size?: number
  has_next?: boolean
}

/** Which amount to show: fees include VAT because that is what the owner pays. */
export function feeAmount(fee: FeeAmounts | null | undefined): number {
  return fee?.incl_vat?.amount ?? 0
}

/** Owners sorted by the fee left on the table (largest first), then by name. */
export function sortOwnersByForgone(owners: FeeOwner[] | null | undefined): FeeOwner[] {
  return [...(owners ?? [])].sort((a, b) => {
    const diff = feeAmount(b.totals?.forgone) - feeAmount(a.totals?.forgone)
    return diff !== 0 ? diff : (a.owner_name ?? '').localeCompare(b.owner_name ?? '')
  })
}

export interface ReportSummary {
  rentalValue: number
  scaleFee: number
  chargedFee: number
  forgone: number
  ownerCount: number
  propertyCount: number
  ownersWithForgone: number
}

/**
 * Totals shown at the top of the report. The server's own totals win; when they are
 * missing we add up the owners so the page still tells the story.
 */
export function summarizeReport(report: DeclarationFeesReport | null | undefined): ReportSummary {
  const owners = report?.owners ?? []
  const sum = (pick: (o: FeeOwner) => number) => owners.reduce((acc, o) => acc + pick(o), 0)
  const t = report?.totals
  return {
    rentalValue: t?.annual_rental_value?.amount ?? sum((o) => o.totals?.annual_rental_value?.amount ?? 0),
    scaleFee: t?.scale_fee ? feeAmount(t.scale_fee) : sum((o) => feeAmount(o.totals?.scale_fee)),
    chargedFee: t?.charged_fee ? feeAmount(t.charged_fee) : sum((o) => feeAmount(o.totals?.charged_fee)),
    forgone: t?.forgone ? feeAmount(t.forgone) : sum((o) => feeAmount(o.totals?.forgone)),
    ownerCount: report?.owner_count ?? owners.length,
    propertyCount: report?.property_count ?? owners.reduce((acc, o) => acc + (o.properties ?? []).length, 0),
    ownersWithForgone: report?.owners_with_forgone ?? owners.filter((o) => feeAmount(o.totals?.forgone) > 0).length
  }
}

// ---------------------------------------------------------------------------
// Tax rates view
// ---------------------------------------------------------------------------

export interface TaxRate {
  category: string
  taxpayer_type: string
  rate_bps: number
  base: string
}

export interface TaxRateGroup {
  taxpayerType: string
  rates: TaxRate[]
}

/**
 * Group rates by rate category, in the order given (the pack's taxpayer categories), unknown ones last;
 * taxes in the order given (the rule set's tax categories).
 */
export function groupRatesByTaxpayer(
  rates: TaxRate[] | null | undefined,
  taxpayerOrder: readonly string[] = [],
  taxOrder: readonly string[] = []
): TaxRateGroup[] {
  const byType = new Map<string, TaxRate[]>()
  for (const r of rates ?? []) {
    const list = byType.get(r.taxpayer_type) ?? []
    list.push(r)
    byType.set(r.taxpayer_type, list)
  }
  const rank = (order: readonly string[], code: string) => {
    const i = order.indexOf(code)
    return i === -1 ? order.length : i
  }
  return [...byType.entries()]
    .sort(([a], [b]) => rank(taxpayerOrder, a) - rank(taxpayerOrder, b))
    .map(([taxpayerType, list]) => ({
      taxpayerType,
      rates: [...list].sort(
        (a, b) => rank(taxOrder, a.category) - rank(taxOrder, b.category)
      )
    }))
}
