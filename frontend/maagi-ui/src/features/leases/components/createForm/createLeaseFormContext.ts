/**
 * Shared state of the create-lease form, provided by CreateLeaseForm.vue and injected by its
 * section components (so they edit the form without prop drilling or mutating props).
 */
import { inject, provide, type ComputedRef, type InjectionKey, type Ref } from 'vue'
import type { LeaseTerms, RentWithholdingRule } from '@/types/lease'
import type {
  CreateLeaseFormState,
  CreateLeaseMode,
} from '../../composables/createLeaseTerms'
import type { CatalogFeeRow } from '../../composables/feeCatalogRows'

export interface CreateLeaseFormContext {
  form: CreateLeaseFormState
  mode: ComputedRef<CreateLeaseMode>
  isProspect: ComputedRef<boolean>
  currency: string
  currencyLabel: string
  money: (amount: number) => string
  formatIso: (iso: string) => string
  endDate: ComputedRef<string>
  endDateInvalid: ComputedRef<boolean>
  listingRent: ComputedRef<number>
  /** The rent was seeded from the prospect's budget (no listing rent on the unit). */
  rentSeededFromBudget: Ref<boolean>
  /** Per-field "needs approval" badges: from the server diff when available, else the client hint. */
  badges: ComputedRef<Record<'rent' | 'deposit' | 'advance' | 'commission' | 'customFees', boolean>>
  feeNeedsApproval: (code: string) => boolean
  /** Catalog fee rows the tenant offers for this lease (agency fee, file fee...). */
  catalogRows: ComputedRef<CatalogFeeRow[]>
  /** False when the tenant's effective catalog does not select this fee code. */
  isOffered: (code: string) => boolean
  /** Unit price of one stamp page, in whole currency units (null when unknown). */
  stampUnitPrice: ComputedRef<number | null>
  /** Tenant default grace days (null when unknown). */
  graceDefault: Ref<number | null>
  /** True when no commission rule / active rental engagement commission was found. */
  commissionUnset: ComputedRef<boolean>
  legalizationAllowed: ComputedRef<boolean>
  terms: Ref<LeaseTerms>
  onRentInput: () => void
  onCommissionEdit: () => void
  onCustodyEdit: () => void
  addFee: () => void
  removeFee: (index: number) => void
  /** The country's renter withholding rule for the lease start's year (null when none). */
  withholdingRule: Ref<RentWithholdingRule | null>
  /** The rule lets the chosen renter withhold on this lease type. */
  withholdingAllowed: ComputedRef<boolean>
  /** The existing renter picked for the lease (null for a new renter, who gets the tax number inline). */
  withholdingRenterId: ComputedRef<string | null>
}

const KEY: InjectionKey<CreateLeaseFormContext> = Symbol('createLeaseForm')

export function provideCreateLeaseForm(ctx: CreateLeaseFormContext) {
  provide(KEY, ctx)
}

export function useCreateLeaseForm(): CreateLeaseFormContext {
  const ctx = inject(KEY)
  if (!ctx) throw new Error('useCreateLeaseForm must be used inside CreateLeaseForm')
  return ctx
}
