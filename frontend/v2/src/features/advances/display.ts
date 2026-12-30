import type { ApiAdvance } from '@/features/owners'
import { titledName } from '@/features/payouts/display'

type Translate = (key: string, named?: Record<string, unknown>) => string

/** The owner's titled name; the API sends none for an owner without an account. */
export const advanceOwner = (
  t: Translate,
  advance: Pick<ApiAdvance, 'owner_name' | 'owner_salutation'>,
) => titledName(t, advance.owner_name, advance.owner_salutation) || t('advances.noAccountOwner')

/** 0 to 100: how much of the principal rent has paid back. */
export function recoveredShare(
  advance: Pick<ApiAdvance, 'principal_amount' | 'outstanding_amount'>,
): number {
  const principal = advance.principal_amount.amount
  if (principal <= 0) return 0
  const share = ((principal - advance.outstanding_amount.amount) / principal) * 100
  return Math.min(100, Math.max(0, share))
}
