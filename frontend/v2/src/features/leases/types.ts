import type { Money } from '@/lib/format'

/**
 * Every lease status (internal/modules/rental/domain/lease_status.go).
 * `cancelled` exists but GET /leases cannot filter on it yet (backend request
 * #12): it is a status a row can show, not one the filter offers.
 */
export const LEASE_STATUSES = [
  'draft',
  'pending',
  'active',
  'expired',
  'terminated',
  'renewed',
  'cancelled',
] as const
export type LeaseStatus = (typeof LEASE_STATUSES)[number]

/** The statuses GET /leases?status= accepts (lease_handler.go leaseFilterConfig). */
export const FILTERABLE_LEASE_STATUSES = [
  'draft',
  'pending',
  'active',
  'expired',
  'terminated',
  'renewed',
] as const satisfies readonly LeaseStatus[]
export type FilterableLeaseStatus = (typeof FILTERABLE_LEASE_STATUSES)[number]

/** Columns GET /leases can sort on (leaseFilterConfig.Sortable); one at a time. */
export const LEASE_SORT_FIELDS = [
  'lease_number',
  'property_name',
  'renter_name',
  'start_date',
  'end_date',
  'rent_amount',
] as const
export type LeaseSortField = (typeof LEASE_SORT_FIELDS)[number]
export interface LeaseSort {
  field: LeaseSortField
  direction: 'asc' | 'desc'
}

/**
 * GET /leases → data.items[]: rentalDomain.Lease with the names joined in for
 * lists (property_name, unit_number, renter_name…). Only the fields the list
 * shows are typed. sub_status is not filled in on the list (only on GET /leases/:id).
 */
export interface ApiLeaseListItem {
  id: string
  lease_number: string
  status: LeaseStatus | string
  property_id: string
  unit_id?: string | null
  renter_id?: string | null
  monthly_rent: Money
  /** Base rent plus recurring fees, when the lease has any. */
  total_monthly_charges?: Money | null
  start_date: string
  end_date: string
  property_name?: string | null
  property_code?: string | null
  unit_number?: string | null
  renter_name?: string | null
  renter_code?: string | null
}

/**
 * GET /leases/stats → data: counts for the whole agency, whatever the list
 * shows. expiring_soon = active leases ending within 60 days (the same window
 * as ?expiring_in_days=60). total_monthly_rent: active leases' rent, in minor
 * units of the agency's currency (not given here: GET /tenants/current).
 */
export interface ApiLeaseStats {
  total: number
  active: number
  draft: number
  expiring_soon: number
  expired: number
  terminated: number
  total_monthly_rent: number
}

/** The list's filters, as kept in the URL. */
export interface LeaseListFilters {
  page: number
  status?: FilterableLeaseStatus
  /** Active leases ending within EXPIRING_WITHIN_DAYS. */
  expiring?: boolean
  search?: string
  sort?: LeaseSort
}

/** The pre-activation gate of a draft or pending lease, else a mirror of its status (lease_status.go). */
export type LeaseSubStatus =
  'ready_for_signature' | 'awaiting_initial_payment' | 'ready_to_activate' | LeaseStatus

/** Who holds the security deposit, or why there is none (lease_deposit_custody.go). */
export const DEPOSIT_CUSTODIES = [
  'held_by_agency',
  'held_by_owner',
  'previously_satisfied',
  'no_deposit_required',
] as const

/** lease_terms.go PaymentFrequency. */
export const PAYMENT_FREQUENCIES = [
  'monthly',
  'bimonthly',
  'quarterly',
  'quadrimonthly',
  'semi_annually',
  'annually',
] as const

/** lease_terms.go RecurringFrequency, for recurring fees. */
export const FEE_FREQUENCIES = ['monthly', 'quarterly', 'annually'] as const

/** A fee on the lease (lease_terms.go RentalFee); only what the page shows. */
export interface ApiRentalFee {
  id?: string
  name: string
  description?: string
  amount: Money
  fee_type?: 'one_time' | 'recurring' | string
  frequency?: string
  refundable?: boolean
  discount?: boolean
}

/**
 * The first payment asked of the renter before the lease can start
 * (lease.go InitialObligation), from its first invoice. Only on GET /leases/:id,
 * and only once that invoice exists.
 */
export interface ApiInitialObligation {
  deposit: Money
  prepaid_rent: Money
  fees: { code: string; label: string; amount: Money }[] | null
  total: Money
  paid: Money
  outstanding: Money
  settled: boolean
}

/**
 * GET /leases/:id → data.lease: the domain Lease with the property, unit and
 * renter joined in (lease_pgx_reader.go leaseEnrichedColumns). Parties are not
 * loaded on this read. Only the fields the page shows are typed.
 */
export interface ApiLease extends ApiLeaseListItem {
  engagement_id?: string | null
  renter_email?: string | null
  renter_phone?: string | null
  security_deposit: Money
  deposit_custody?: string
  lease_type?: LeaseType | string
  sub_status?: LeaseSubStatus | string
  initial_obligation?: ApiInitialObligation | null
  signed_date?: string | null
  move_in_date?: string | null
  move_out_date?: string | null
  termination_date?: string | null
  termination_reason?: string | null
  lease_terms?: {
    payment_day?: number
    payment_frequency?: string
    grace_period_days?: number
    special_conditions?: string[] | null
    auto_renewal?: boolean
    pets_allowed?: boolean
    sublet_allowed?: boolean
    utilities_included?: string[] | null
    termination_notice_days?: number
    late_fee_percentage?: number
    late_fee_amount?: Money | null
    rent_increase_on_renewal?: number
  } | null
  /** The lease's own billing overrides (lease_settings); absent fields follow the agency. */
  settings?: {
    payment_profile?: {
      basis?: string
      frequency?: string
      due_day?: number
      grace_days?: number
      first_payment?: {
        deposit_months?: number
        prepaid_rent_months?: number | null
        fee_codes?: string[] | null
      } | null
      [other: string]: unknown
    } | null
    first_payment?: {
      fee_quantities?: Record<string, number> | null
      fee_amounts?: Record<string, number> | null
      [other: string]: unknown
    } | null
  } | null
  rental_conditions?: {
    pet_deposit?: Money | null
    pet_rent_surcharge?: Money | null
    allowed_pet_types?: string[] | null
    parking_spaces?: number
    storage_included?: boolean
    fees?: { one_time_fees?: ApiRentalFee[] | null; recurring_fees?: ApiRentalFee[] | null } | null
  } | null
  created_at: string
  updated_at: string
  first_payment_composition_choice?: string
  /** The days the renter keeps the owner's tax instalment back; no `to` = open-ended. */
  rent_withholding?: { from: string; to?: string | null } | null
}

/**
 * GET /leases/:id/payment-summary → data (payment_summary.go), from the
 * lease's invoices between its start and today. Amounts are minor units of
 * `currency`, sent as JSON numbers. total_arrears is what is due now and
 * unpaid; total_outstanding adds what is billed but not due yet.
 */
export interface ApiLeasePaymentSummary {
  period: { from: string; to: string }
  total_due: number
  total_paid: number
  total_arrears: number
  total_outstanding: number
  collection_rate: number
  payments_expected?: number
  payments_received?: number
  payments_overdue?: number
  currency: string
}

/**
 * GET /leases/:id/payments → data.payments[]: one row per invoice of the lease
 * (source "invoice"), then the payments recorded without an invoice (source
 * "advance"). cmd/api/bootstrap/modules/financial_invoice_adapters.go.
 */
export interface ApiLeasePaymentRow {
  id: string
  source: 'invoice' | 'advance' | string
  invoice_id?: string | null
  invoice_number?: string
  amount_due: Money
  amount_paid: Money
  due_date: string
  paid_date?: string | null
  period_start?: string | null
  period_end?: string | null
  /** Server-rendered in the request's language ("Jan 2026"); absent on some rows. */
  period?: { index: number; label: string } | null
  status: 'pending' | 'paid' | 'overdue' | 'partial' | 'cancelled' | 'refunded' | 'failed' | string
  /** "pending" while a cheque or transfer waits to clear. */
  clearance_status?: string
  pending_amount?: number
  /** The staged payment while it clears: what clear and reverse act on. */
  payment_id?: string | null
}

// --- New lease -------------------------------------------------------------------

/** The two lease types the first invoice is composed for (lease_crud.go LeaseType). */
export const LEASE_TYPES = ['residential', 'commercial'] as const
export type LeaseType = (typeof LEASE_TYPES)[number]

/** Who holds the deposit of a new lease; empty = the agency's default holder. */
export const NEW_LEASE_CUSTODIES = ['held_by_agency', 'held_by_owner'] as const
export type NewLeaseCustody = (typeof NEW_LEASE_CUSTODIES)[number]

/** A renter as GET /renters lists it; only what the New Lease picker shows. */
export interface ApiRenterOption {
  id: string
  renter_code?: string | null
  renter_type?: string
  full_name?: string
  first_name?: string | null
  last_name?: string | null
  company_name?: string | null
  email?: string
  phone?: string
  status: string
}

/** GET /renters → data (renter_service.go EnrichedRenterProfilesResponse). */
export interface ApiRenterPage {
  renter_profiles: ApiRenterOption[] | null
  total: number
  page: number
  page_size: number
}

/** A fee on a new lease (lease_terms.go RentalFee). */
export interface RentalFeePayload {
  name: string
  amount: Money
  fee_type: 'one_time' | 'recurring'
  frequency?: (typeof FEE_FREQUENCIES)[number]
  refundable: boolean
  mandatory: boolean
  tax_exempt: boolean
  discount?: boolean
}

/** The renter created with the lease (renter_service.go CreateRenterProfileRequest). */
export interface NewRenterPayload {
  renter_type: string
  salutation?: string
  registration_number?: string
  id_type?: string
  id_number?: string
  first_name: string
  last_name: string
  company_name?: string
  contact_person_name?: string
  /** An organisation's legal form, from the country. */
  legal_form?: string
  postal_address?: { fields: Record<string, string> }
  /** An organisation's tax number, in the country's format (party_tax_identity). */
  tax_number?: string
  email: string
  phone: string
}

/** POST /leases body (lease_service.go CreateLeaseRequest), as the form sends it. */
export interface CreateLeasePayload {
  property_id: string
  unit_id: string
  engagement_id: string
  renter_id?: string
  new_renter?: NewRenterPayload
  /** An approved prospect: the server converts them to the renter. */
  prospect_id?: string
  monthly_rent: Money
  security_deposit: Money
  deposit_custody?: (typeof DEPOSIT_CUSTODIES)[number]
  start_date: string
  end_date: string
  lease_type: LeaseType
  composition_choice?: 'enregistrement' | 'legalisation'
  rental_conditions?: {
    utilities_included?: string[]
    pet_deposit?: Money
    pet_rent_surcharge?: Money
    allowed_pet_types?: string[]
    parking_included?: boolean
    parking_spaces?: number
    storage_included?: boolean
    fees?: { one_time_fees: RentalFeePayload[]; recurring_fees: RentalFeePayload[] }
  }
  /** Replaces the server's default terms as a whole (lease_crud.go), so it is sent complete. */
  lease_terms?: {
    payment_day: number
    payment_frequency: (typeof PAYMENT_FREQUENCIES)[number]
    grace_period_days: number
    late_fee_percentage: number
    renewal_notice_period: number
    max_occupants: number
    auto_renewal: boolean
    pets_allowed: boolean
    smoking_allowed: boolean
    utilities_included: string[]
    special_conditions: string[]
    late_fee_grace_days?: number
    renewable?: boolean
    termination_notice_days?: number
    security_deposit_refundable?: boolean
    sublet_allowed?: boolean
    late_fee_amount?: Money
    rent_increase_on_renewal?: number
  }
  commission_override?: { type: 'percent'; rate_percent: number } | { type: 'fixed'; amount: Money }
  rent_withholding?: { from: string }
  settings?: {
    payment_profile?: {
      basis?: BillingBasis
      frequency?: PaymentFrequency
      due_day?: number
      grace_days?: number
      first_payment?: { deposit_months?: number; prepaid_rent_months?: number }
    }
    first_payment?: {
      fee_quantities?: Record<string, number>
      fee_amounts?: Record<string, number>
      /** A direct lease: no first invoice (payment_profile.go FirstPaymentInputs.Skip). */
      skip?: boolean
    }
  }
}

/** rent is due at the start (advance) or the end (arrears) of its period (payment_profile.go). */
export const BILLING_BASES = ['advance', 'arrears'] as const
export type BillingBasis = (typeof BILLING_BASES)[number]
export type PaymentFrequency = (typeof PAYMENT_FREQUENCIES)[number]

/** The lease_terms a New Lease sends (lease_terms.go LeaseTerms). */
export interface LeaseTermsPayload {
  payment_day: number
  payment_frequency: PaymentFrequency
  grace_period_days: number
  /** Basis points; 0 when a fixed late_fee_amount is set. */
  late_fee_percentage: number
  auto_renewal: boolean
  termination_notice_days: number
  smoking_allowed: boolean
  utilities_included: string[]
  special_conditions: string[]
  /** Basis points: 500 = 5 %. */
  rent_increase_on_renewal?: number
  late_fee_amount?: Money
  pets_allowed: boolean
  sublet_allowed: boolean
  renewable: boolean
  renewal_notice_period: number
  max_occupants: number
  security_deposit_refundable: boolean
}

export type CommissionOverridePayload =
  { type: 'percent'; rate_percent: number } | { type: 'fixed'; amount: Money }

/** lease_party.go PartyRole, other than the primary renter. */
export const PARTY_ROLES = [
  'co_renter',
  'occupant',
  'guarantor',
  'cosigner',
  'authorized_agent',
] as const
export type PartyRole = (typeof PARTY_ROLES)[number]

/** GET /settings/financial/effective: the agency's payment terms and first payment. */
export interface ApiFinancialDefaults {
  payment_profile: {
    effective: {
      basis?: string
      frequency?: string
      due_day?: number
      grace_days?: number
    }
  }
  first_payment: {
    effective: { deposit_months?: number; prepaid_rent_months?: number }
  }
}

/** GET /leases/withholding-rule: who may withhold the owner's tax from the rent. */
export interface ApiWithholdingRule {
  renter_types: string[]
  lease_types: string[]
  /** The renter's tax number must be recorded before it withholds (Côte d'Ivoire). */
  requires_renter_tax_number?: boolean
  rates: { rate_category: string; rate_bps: number }[]
}

/** One catalog fee rule of the first-invoice preview (first_invoice_preview.go). */
export interface ApiFirstInvoiceFeeRule {
  code: string
  kind: string
  amount: string
  applies_here: boolean
  in_fee_codes: boolean
  operator_input: boolean
  quantity?: number
  applied: boolean
  reason?: string
  computed_minor?: number
}

/** One line of the first-invoice preview. */
export interface ApiFirstInvoiceLine {
  code: string
  description: string
  kind: string
  quantity: number
  unit_price_minor: number
  total_minor: number
  /** A catalog fee's name by language; absent for the deposit, the rent ahead and custom lines. */
  translations?: Record<string, string> | null
}

/** GET /settings/config/first-invoice → data: the first invoice the agency's rules give. */
export interface ApiFirstInvoicePreview {
  rules_only: boolean
  currency: string
  deposit_months: number
  prepaid_months: number
  profile_rules: { name: string; value: string | number; level: string }[] | null
  fee_rules: ApiFirstInvoiceFeeRule[] | null
  lines: ApiFirstInvoiceLine[] | null
  total_minor: number
}

/** The first-invoice inputs of an unsaved lease (the preview's query). */
export interface FirstInvoicePreviewInput {
  rent?: number
  currency: string
  leaseType: LeaseType
  compositionChoice?: 'enregistrement' | 'legalisation'
  termMonths?: number
  depositMonths?: number
  prepaidMonths?: number
  feeQuantities?: Record<string, number>
  feeAmounts?: Record<string, number>
  customLines?: { label: string; amount: number; discount: boolean }[]
}

/** The fields of PATCH /leases/:id that the edit form changes (PatchLeaseRequest). */
export type LeaseChanges = Partial<
  Pick<
    CreateLeasePayload,
    | 'monthly_rent'
    | 'security_deposit'
    | 'deposit_custody'
    | 'start_date'
    | 'end_date'
    | 'lease_type'
    | 'composition_choice'
    | 'lease_terms'
    | 'rental_conditions'
    | 'settings'
  >
>

/** The amendments v2 makes: the two that change the lease itself on approval. */
export const AMENDMENT_TYPES = ['rent_change', 'term_extension'] as const
export type AmendmentType = (typeof AMENDMENT_TYPES)[number]

/** GET /leases/:id/amendments → data[] (lease_amendment.go). */
export interface ApiLeaseAmendment {
  id: string
  amendment_number: string
  amendment_type: AmendmentType | string
  status: 'draft' | 'pending_approval' | 'approved' | 'rejected' | 'superseded' | string
  effective_date: string
  description: string
  previous_rent?: Money | null
  new_rent?: Money | null
  previous_end_date?: string | null
  new_end_date?: string | null
  rejection_reason?: string
}

/** POST /leases/:id/amendments: dates are days (YYYY-MM-DD), not timestamps. */
export interface CreateAmendmentPayload {
  amendment_type: AmendmentType
  effective_date: string
  description: string
  new_rent?: Money
  new_end_date?: string
}

export const TRANSFER_TYPES = ['full_transfer', 'sublease', 'assignment'] as const
export const DEPOSIT_ACTIONS = ['transfer', 'refund_and_collect', 'retain'] as const

/** GET /leases/:id/transfers → data[] (lease_transfer.go). */
export interface ApiLeaseTransfer {
  id: string
  from_renter_id: string
  to_renter_id: string
  transfer_type: string
  status: string
  effective_date: string
  description: string
  deposit_action: string
  new_monthly_rent?: Money | null
  transfer_fee?: Money | null
  rejection_reason?: string
}

/** POST /leases/:id/transfers: the date is a day (YYYY-MM-DD). */
export interface CreateTransferPayload {
  to_renter_id: string
  transfer_type: (typeof TRANSFER_TYPES)[number]
  deposit_action: (typeof DEPOSIT_ACTIONS)[number]
  effective_date: string
  description: string
  new_monthly_rent?: Money
  transfer_fee?: Money
}

/** /commission-rules (commission_rule_handler.go); only what the lease page uses. */
export interface ApiCommissionRule {
  id: string
  scope: 'tenant' | 'engagement' | 'property' | 'unit' | 'lease' | string
  calc_type: 'percentage' | 'fixed' | 'tiered' | string
  rate_percent?: number
  amount?: Money | null
  effective_from?: string | null
  effective_to?: string | null
}

export type CommissionRulePayload = {
  scope: 'lease'
  scope_id: string
  kind: 'management'
  effective_from?: string
} & ({ calc_type: 'percentage'; rate_percent: number } | { calc_type: 'fixed'; amount: Money })

/** GET /leases/:id/parties → data.parties[] (lease_party.go). */
export interface ApiLeaseParty {
  id: string
  /** None for a person who is not a renter. */
  renter_id?: string | null
  salutation?: string | null
  full_name?: string | null
  phone?: string | null
  email?: string | null
  responsible_share?: number | null
  notes?: string | null
  role: string
  renter_name?: string | null
  renter_code?: string | null
}
