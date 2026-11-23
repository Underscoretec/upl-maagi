/**
 * Client-side "needs approval" hint for the create-lease form.
 *
 * The agency policy is "any change from the default terms needs agency-owner approval". This
 * module only computes a HINT by comparing the proposed terms with the defaults the form was
 * seeded with; the authoritative check will come from the backend. It is deliberately isolated
 * behind one function so the implementation can be swapped for a server-driven one without
 * touching the form.
 */
import { computed, type Ref } from 'vue'
import type { CommissionType, CreateLeaseMode, FeeRow } from './createLeaseTerms'
import { activeFees } from './createLeaseTerms'

export type ApprovalDifferenceKey =
  | 'rent'
  | 'deposit'
  | 'advance'
  | 'commission'
  | 'discount'
  | 'customFee'
  | 'feeOverride'

export interface ApprovalTerms {
  rent: number
  depositMonths: number
  advanceMonths: number
  commissionType: CommissionType
  commissionValue: number
  fees: FeeRow[]
  /** Edited catalog fees by code: any override of a priced catalog fee is a deviation. */
  feeOverrides?: Record<string, unknown>
}

export interface ApprovalDefaults {
  /** Unit listing rent. Only a default for a prospect; null/undefined = no rent default. */
  rent?: number | null
  depositMonths: number
  advanceMonths: number
  /** Resolved agency commission; null when none could be resolved (no commission hint then). */
  commission: { type: CommissionType; value: number } | null
}

export interface ApprovalDifference {
  key: ApprovalDifferenceKey
  /** Label of the discount / custom fee row, when the difference is a row. */
  label?: string
}

export interface ApprovalHint {
  required: boolean
  count: number
  differences: ApprovalDifference[]
  changed: Record<'rent' | 'deposit' | 'advance' | 'commission', boolean>
  /** Catalog fee codes whose amount was edited. */
  feeOverrideCodes: string[]
}

export function computeApprovalHint(
  terms: ApprovalTerms,
  defaults: ApprovalDefaults,
  mode: CreateLeaseMode,
): ApprovalHint {
  const changed = {
    // A direct lease is entered at its own actual rent: only agency settings can deviate.
    rent:
      mode === 'prospect' &&
      defaults.rent != null &&
      defaults.rent > 0 &&
      Number(terms.rent) !== defaults.rent,
    deposit: terms.depositMonths !== defaults.depositMonths,
    // A direct lease has no first invoice, so advance rent is not part of its compared terms.
    advance: mode === 'prospect' && terms.advanceMonths !== defaults.advanceMonths,
    commission:
      defaults.commission != null &&
      (terms.commissionType !== defaults.commission.type ||
        Number(terms.commissionValue) !== defaults.commission.value),
  }

  const differences: ApprovalDifference[] = []
  if (changed.rent) differences.push({ key: 'rent' })
  if (changed.deposit) differences.push({ key: 'deposit' })
  if (changed.advance) differences.push({ key: 'advance' })
  if (changed.commission) differences.push({ key: 'commission' })
  // Every discount and every custom fee is a deviation from the default document.
  for (const row of activeFees(terms.fees)) {
    differences.push({
      key: row.kind === 'discount' ? 'discount' : 'customFee',
      label: row.label.trim() || undefined,
    })
  }
  const feeOverrideCodes = Object.keys(terms.feeOverrides ?? {})
  for (const code of feeOverrideCodes) differences.push({ key: 'feeOverride', label: code })
  return {
    required: differences.length > 0,
    count: differences.length,
    differences,
    changed,
    feeOverrideCodes,
  }
}

/** What the server's approval diff says changed, per form field (codes are first-payment line codes). */
export interface ServerApprovalChanges {
  rent: boolean
  deposit: boolean
  advance: boolean
  commission: boolean
  /** A custom or recurring fee / discount differs. */
  customFees: boolean
  /** Catalog fee codes that differ (from `fee:<code>` or a bare code). */
  feeCodes: string[]
}

export function serverApprovalChanges(
  diff: { code: string }[] | null | undefined,
): ServerApprovalChanges {
  const out: ServerApprovalChanges = {
    rent: false,
    deposit: false,
    advance: false,
    commission: false,
    customFees: false,
    feeCodes: [],
  }
  for (const { code } of diff ?? []) {
    if (code === 'rent') out.rent = true
    else if (code === 'security_deposit') out.deposit = true
    else if (code.startsWith('prepaid_rent')) out.advance = true
    else if (code === 'agency_commission') out.commission = true
    else if (code === 'recurring_fee' || code.startsWith('custom_fee')) out.customFees = true
    else out.feeCodes.push(code.startsWith('fee:') ? code.slice(4) : code)
  }
  return out
}

/** Reactive wrapper used by the form. */
export function useCreateLeaseApproval(
  terms: Ref<ApprovalTerms>,
  defaults: Ref<ApprovalDefaults>,
  mode: Ref<CreateLeaseMode>,
) {
  const hint = computed(() => computeApprovalHint(terms.value, defaults.value, mode.value))
  return { hint }
}
