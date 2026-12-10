/**
 * Resolves the agency commission that applies to a property by default, for the create-lease form.
 *
 * Mirrors the billing posting path: an authored commission rule wins; otherwise the property's
 * ACTIVE RENTAL engagement's commission applies (percent -> commission_rate %, fixed ->
 * commission_amount). When neither exists the result is null and the form shows "not set"
 * (never a silent 0).
 */
import { commissionRuleApi } from '@/services/commissionRuleApi'
import { engagementApi } from '@/services/engagementApi'
import { fromMinorUnits } from '@/utils/currency'
import type { Engagement } from '@/types/engagement'
import type { CommissionType } from './createLeaseTerms'

export interface ResolvedCommission {
  type: CommissionType
  value: number
  source: 'rule' | 'engagement'
}

/** The engagement wire shape carries more commission fields than the shared FE type declares. */
type EngagementWire = Omit<Engagement, 'commission_type' | 'commission_rate' | 'commission_amount'> & {
  commission_type?: string | null
  commission_rate?: number | null
  /** Minor units, either a bare number or a { amount, currency } money object. */
  commission_amount?: number | { amount?: number; currency?: string } | null
  commission_currency?: string | null
}

/** Commission of the active rental engagement, or null when it has none configured. */
export function engagementCommission(
  engagements: Engagement[] | null | undefined,
  currency: string,
): ResolvedCommission | null {
  const rental = ((engagements ?? []) as EngagementWire[]).find(
    (e) => e.engagement_type === 'rental' && e.status === 'active',
  )
  if (!rental) return null
  if (rental.commission_type === 'fixed') {
    const raw = rental.commission_amount
    const minor = typeof raw === 'number' ? raw : (raw?.amount ?? 0)
    const cur =
      (typeof raw === 'object' && raw?.currency) || rental.commission_currency || currency
    return minor > 0 ? { type: 'fixed', value: fromMinorUnits(minor, cur), source: 'engagement' } : null
  }
  const rate = rental.commission_rate
  return typeof rate === 'number' && rate > 0
    ? { type: 'percent', value: rate, source: 'engagement' }
    : null
}

export async function resolveCommissionDefault(
  params: { propertyId: string; unitId?: string; currency: string },
): Promise<ResolvedCommission | null> {
  const { propertyId, unitId, currency } = params
  if (!propertyId) return null
  try {
    const rule = await commissionRuleApi.effective({ propertyId, unitId, kind: 'management' })
    if (rule) {
      return rule.calcType === 'fixed'
        ? {
            type: 'fixed',
            value: fromMinorUnits(rule.amount?.amount ?? 0, rule.amount?.currency || currency),
            source: 'rule',
          }
        : { type: 'percent', value: rule.ratePercent ?? 0, source: 'rule' }
    }
  } catch {
    // fall through to the engagement
  }
  try {
    return engagementCommission(await engagementApi.getByProperty(propertyId), currency)
  } catch {
    return null
  }
}
