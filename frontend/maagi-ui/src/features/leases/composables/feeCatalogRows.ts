/**
 * Fee rows of the "Fees & charges" section, driven by the tenant's effective fee catalog (and the
 * preview's fee rules when available) instead of being hardcoded. Pure: no Vue or network imports.
 *
 * Catalog amounts: percent kinds are basis points (10000 = 100% = 1 x rent), fixed kinds are minor units.
 * An edited factor is stored as an override and sent as fee_amounts[code] (minor units).
 */
import type { EffectiveFee } from '@/services/leaseDefaultsApi'
import type { PreviewFeeRule } from '@/services/configApi'
import { fromMinorUnits } from '@/utils/currency'
import {
  amountToFactor,
  factorToAmount,
  KEY_MONEY_CODE,
  overrideAmount,
  RECURRING_FEES_CODE,
  STAMP_DUTY_CODE,
  type FeeOverride,
  type FeeRowMode,
} from './createLeaseTerms'

export type { FeeOverride, FeeRowMode }

export interface CatalogFeeRow {
  code: string
  label: string
  mode: FeeRowMode
  /** Catalog default in the row's unit. */
  defaultFactor: number
  /** Not in the agency's default selection: billed only when the agent turns it on for this lease. */
  optional?: boolean
}

/** Codes rendered by their own widgets (formalities, key money, charges): never generic rows. */
const DEDICATED_CODES = new Set<string>([
  STAMP_DUTY_CODE,
  KEY_MONEY_CODE,
  RECURRING_FEES_CODE,
  'registration_fee',
  'registration_fee_fixed',
  'legalization_fee',
  'renewal_fee',
])

const round2 = (n: number) => Math.round(n * 100) / 100

export function isDedicatedFeeCode(code: string): boolean {
  return DEDICATED_CODES.has(code)
}

/** The factor to display in a row: the override (re-expressed in the row's unit) or the default. */
export function rowFactor(
  row: CatalogFeeRow,
  override: FeeOverride | undefined,
  rent: number,
): number {
  if (!override) return row.defaultFactor
  if (override.mode === row.mode) return override.value
  return amountToFactor(row.mode, overrideAmount(override, rent), rent)
}

/** Amount (whole currency units) a row currently stands for. */
export function rowAmount(
  row: CatalogFeeRow,
  override: FeeOverride | undefined,
  rent: number,
): number {
  return factorToAmount(row.mode, rowFactor(row, override, rent), rent)
}


function labelOf(fee: EffectiveFee, locale: string): string {
  const tr = fee.translations ?? {}
  return tr[locale] || tr.fr || tr.en || fee.code
}

/**
 * Generic fee rows the tenant's catalog offers: selected in first_payment.fee_codes, applicable to
 * the lease context (preview rules, when known) and priced from the monthly rent or a flat amount.
 * `selectedCodes` null = unknown (no rows rather than guessing).
 */
export function buildCatalogFeeRows(input: {
  catalog: EffectiveFee[] | null | undefined
  selectedCodes: string[] | null | undefined
  rules?: PreviewFeeRule[] | null
  locale: string
  currency: string
}): CatalogFeeRow[] {
  const { catalog, selectedCodes, rules, locale, currency } = input
  if (!catalog?.length || !selectedCodes) return []
  const selected = new Set(selectedCodes)
  const ruleByCode = new Map((rules ?? []).map((r) => [r.code, r]))
  const rows: CatalogFeeRow[] = []
  for (const fee of catalog) {
    if (isDedicatedFeeCode(fee.code)) continue
    // Fees outside the default selection are offered as optional rows (off until turned on).
    const optional = selected.size > 0 && !selected.has(fee.code)
    const rule = ruleByCode.get(fee.code)
    if (rule && (!rule.appliesHere || rule.operatorInput)) continue
    // An optional fee is only offered once the preview confirms it applies to this lease.
    if (optional && !rule) continue
    const raw = Number(fee.defaultAmount) || 0
    let mode: FeeRowMode
    let defaultFactor: number
    const kind = fee.defaultKind as string
    if (kind === 'percent_of_base' && (!rule?.base || rule.base === 'monthly_rent')) {
      mode = 'multiple'
      defaultFactor = round2(raw / 10000)
    } else if (kind === 'percent_of_monthly_rent') {
      mode = 'percent'
      defaultFactor = round2(raw / 100)
    } else if (kind === 'fixed') {
      mode = 'amount'
      defaultFactor = fromMinorUnits(raw, currency)
    } else {
      continue
    }
    rows.push({ code: fee.code, label: labelOf(fee, locale), mode, defaultFactor, ...(optional ? { optional } : {}) })
  }
  return rows
}

/** True when a dedicated code (key money, stamp duty, charges) is offered by the tenant. null = unknown -> offered. */
export function isCodeOffered(code: string, selectedCodes: string[] | null | undefined): boolean {
  return !selectedCodes || selectedCodes.length === 0 || selectedCodes.includes(code)
}
