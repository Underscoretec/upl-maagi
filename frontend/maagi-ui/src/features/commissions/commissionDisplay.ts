/**
 * Display helpers shared by the commission cards (agency default, lease, unit,
 * property, engagement). Amounts on a rule are minor units + currency; always
 * convert through the currency utilities (never a hardcoded x100).
 */
import type { CommissionRule } from '@/services/commissionRuleApi'
import { formatMoney, fromMinorUnits } from '@/utils/currency'

/** Today as a YYYY-MM-DD string in the viewer's local calendar (default for "From" inputs). */
export function todayInputValue(now: Date = new Date()): string {
  const y = now.getFullYear()
  const m = String(now.getMonth() + 1).padStart(2, '0')
  const d = String(now.getDate()).padStart(2, '0')
  return `${y}-${m}-${d}`
}

/** "5%" or a formatted fixed amount. */
export function formatRuleValue(rule: Pick<CommissionRule, 'calcType' | 'ratePercent' | 'amount'>): string {
  if (rule.calcType === 'percentage') return `${rule.ratePercent ?? 0}%`
  const cur = rule.amount?.currency ?? ''
  return formatMoney(fromMinorUnits(rule.amount?.amount ?? 0, cur), cur || undefined)
}

/** True when the rule applies at `now` (open-ended on either side allowed). */
export function isRuleInEffect(
  rule: Pick<CommissionRule, 'effectiveFrom' | 'effectiveTo'>,
  now: Date = new Date(),
): boolean {
  if (rule.effectiveFrom && new Date(rule.effectiveFrom) > now) return false
  if (rule.effectiveTo && new Date(rule.effectiveTo) <= now) return false
  return true
}

/** Newest period first; rules without a start date (all periods) sort last. */
export function sortRulesNewestFirst(rules: CommissionRule[]): CommissionRule[] {
  return [...rules].sort((a, b) => {
    const av = a.effectiveFrom ? new Date(a.effectiveFrom).getTime() : -Infinity
    const bv = b.effectiveFrom ? new Date(b.effectiveFrom).getTime() : -Infinity
    if (av === bv) return 0
    return av < bv ? 1 : -1
  })
}
