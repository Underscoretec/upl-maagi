import type { Money } from './api'

export interface Lease {
  id: string
  leaseNumber?: string
  /** How the lease is billed: 'invoice' (rent notices) or 'schedule' (legacy rent payments). */
  billingMode?: 'invoice' | 'schedule'
  propertyId: string
  propertyName?: string
  propertyAddress?: string

  // Unit reference (required for all leases in unit-centric model)
  unitId?: string // For multi-unit properties
  unitNumber?: string // Display: e.g., "Apt 2B"
  engagementId?: string // Managing engagement (for the commission preview chain)

  // Renter information (the person renting the property)
  // Note: "renterId" refers to the lessee, NOT the multi-tenancy tenant
  renterId?: string // Primary renter ID (preferred field)
  renterName?: string
  /** The renter's title code (mr, mrs ...); none for a company. */
  renterSalutation?: string
  renterEmail?: string
  renterPhone?: string

  // Legacy fields - kept for backward compatibility
  // TODO: Migrate to renterId in future release
  tenantId: string // @deprecated Use renterId instead
  tenantName?: string // @deprecated Use renterName instead
  tenantEmail?: string // @deprecated Use renterEmail instead
  tenantPhone?: string // @deprecated Use renterPhone instead

  // Landlord reference
  landlordId?: string
  landlordName?: string

  // Multi-party support (co-renters, guarantors, etc.)
  parties?: LeaseParty[]
  sendPortalInvite?: boolean // Send portal invite on activation

  startDate: string
  endDate: string
  rentAmount: number
  rentCurrency?: string
  totalMonthlyCharges?: number // Base rent + all recurring fees
  recurringCharges?: { name: string; amount: number; frequency: string }[]
  securityDeposit: number
  // How the deposit is held (read; mirrors backend deposit_custody).
  depositCustody?: DepositCustody
  // Renter withholding at source (read; backend rent_withholding): YYYY-MM-DD dates, absent = none.
  rentWithholding?: RentWithholding
  paymentDay: number // Day of month rent is due (cadence override wins over lease_terms.payment_day)
  // Resolved payment frequency — wins from settings.payment_profile.frequency when set,
  // else lease_terms.payment_frequency, else 'monthly'. Use this for display, not
  // raw lease_terms.
  paymentFrequency?: string
  // Raw cadence override JSONB from the backend — { payment_profile: { ... } } | null.
  // Consumed by the LeaseDetailView watcher to feed LeasePaymentTermsCard.
  settings?: any
  status: LeaseStatus
  // Computed pre-activation gate (read-only; backend ComputeSubState). Present on
  // the lease detail response; absent on list rows.
  subStatus?: LeaseSubStatus
  // Resolved initial obligation (deposit + prepaid + fees from tenant config) with
  // paid/outstanding/settled — present on the detail response for pre-active leases.
  initialObligation?: LeaseInitialObligation
  type: LeaseType
  terms: LeaseTerms
  fees?: RentalFees // Additional rental fees (one-time and recurring)
  documents: LeaseDocument[]
  payments: LeasePayment[]
  renewalOptions?: LeaseRenewalOptions
  specialClauses?: string[]
  notes?: string
  createdBy: string
  createdAt: string
  updatedAt: string
}

// =============================================================================
// Lease Party Types (Multi-Party Lease Support)
// =============================================================================

export type PartyRole =
  | 'primary_renter' // Main responsible party
  | 'co_renter' // Joint tenant with equal responsibility
  | 'occupant' // Lives there but not financially responsible
  | 'guarantor' // Financial guarantor (doesn't live there)
  | 'cosigner' // Co-signs but doesn't live there
  | 'authorized_agent' // Can act on behalf of primary renter

export interface LeaseParty {
  id: string
  leaseId: string
  renterId: string
  renterName?: string
  renterSalutation?: string
  renterEmail?: string
  renterPhone?: string
  role: PartyRole
  isPrimary: boolean
  isFinanciallyResponsible: boolean
  isOccupant: boolean
  addedAt: string
  addedBy?: string
  notes?: string
}

export interface AddLeasePartyRequest {
  renterId: string
  role: PartyRole
  isFinanciallyResponsible?: boolean
  isOccupant?: boolean
  notes?: string
}

export interface UpdateLeasePartyRequest {
  role?: PartyRole
  isFinanciallyResponsible?: boolean
  isOccupant?: boolean
  notes?: string
}

export type LeaseStatus =
  | 'draft'
  | 'pending'
  | 'pending_approval'
  | 'active'
  | 'expiring_soon'
  | 'expired'
  | 'terminated'
  | 'renewed'
  | 'cancelled'

export type LeaseType =
  | 'residential'
  | 'commercial'
  | 'short_term'
  | 'month_to_month'
  | 'fixed_term'

export interface LeaseTerms {
  duration: number // in months
  autoRenewal: boolean
  noticePeriod: number // days
  rentIncreaseRate?: number // percentage
  rentIncreaseFrequency?: 'annual' | 'biennial' | 'fixed'
  lateFeeAmount?: number
  lateFeeGracePeriod?: number // days
  utilities: {
    included: string[]
    tenantResponsible: string[]
  }
  maintenance: {
    landlordResponsible: string[]
    tenantResponsible: string[]
  }
  pets: {
    allowed: boolean
    deposit?: number
    monthlyFee?: number
    restrictions?: string[]
  }
  subletting: {
    allowed: boolean
    requiresApproval: boolean
  }
  parkingSpaces?: number
  storageUnit?: boolean
}

// Money as returned by the backend (minor units).
export interface LeaseMoney {
  amount: number
  currency: string
}

export interface LeaseObligationFee {
  code: string
  label: string
  amount: LeaseMoney
}

// GET /leases/:id → data.initial_obligation
export interface LeaseInitialObligation {
  deposit: LeaseMoney
  prepaid_rent: LeaseMoney
  fees: LeaseObligationFee[]
  total: LeaseMoney
  paid: LeaseMoney
  outstanding: LeaseMoney
  settled: boolean
}

export interface LeaseDocument {
  id: string
  name: string
  type: 'lease_agreement' | 'addendum' | 'inspection_report' | 'insurance' | 'other'
  url: string
  uploadedAt: string
  uploadedBy: string
  size: number
  mimeType: string
}

export interface LeasePayment {
  id: string
  leaseId: string
  amount: number
  dueDate: string
  paidDate?: string
  paymentMethod?: 'bank_transfer' | 'check' | 'cash' | 'online' | 'other'
  status: 'pending' | 'paid' | 'late' | 'partial' | 'waived'
  type: 'rent' | 'security_deposit' | 'late_fee' | 'damage' | 'utility' | 'other'
  transactionId?: string
  notes?: string
}

export interface LeaseRenewalOptions {
  renewable: boolean
  renewalTerms?: Partial<LeaseTerms>
  renewalRentAmount?: number
  renewalNoticePeriod: number // days
  maxRenewals?: number
  currentRenewalCount?: number
}

/** Renter/party type — mirrors backend domain.RenterType. */
export type RenterType =
  | 'individual' | 'individual_enterprise' | 'company' | 'nonprofit' | 'public_body' | 'other_organization'
  | 'association' | 'government'

/** How the security deposit is held — mirrors backend domain.DepositCustody. */
export type DepositCustody =
  | 'held_by_agency'
  | 'held_by_owner'
  | 'previously_satisfied'
  | 'no_deposit_required'

/**
 * Computed lease pre-activation gate — mirrors backend domain.LeaseSubState
 * (ComputeSubState). Draft/pending resolve to one of the first three; terminal
 * statuses mirror `status`.
 */
export type LeaseSubStatus =
  | 'ready_for_signature'
  | 'awaiting_initial_payment'
  | 'ready_to_activate'
  | 'active'
  | 'expired'
  | 'terminated'
  | 'renewed'
  | 'cancelled'

/**
 * Inline new-renter payload for the unified New Lease flow (Mode B). Mirrors the
 * backend services.CreateRenterProfileRequest (new_renter block). Sent snake_case
 * by leaseApi.createLease. Individual requires first/last name; company/
 * association/government require companyName.
 */
export interface NewRenterInput {
  renterType: RenterType
  legalForm?: string // legal form code of an organisation
  firstName?: string
  lastName?: string
  companyName?: string
  registrationNumber?: string
  taxNumber?: string // fiscal number; never for a private individual
  contactPersonName?: string
  salutation?: string // title code of the renter, or of the contact person for a company
  email: string // required by backend
  phone: string // required by backend
  secondaryPhone?: string
  /** Postal address (boite postale) of an organisation, when the country asks for it. */
  postalAddress?: { fields: Record<string, string>; line?: string } | null
  idType?: string
  idNumber?: string
}

/**
 * Unified New Lease request. Exactly one of `renterId` (existing),
 * `newRenter` (inline), or `prospectId` (approved prospect) identifies the party;
 * the backend rejects more than one. `renterId` remains optional so the new-party
 * and prospect modes don't require it.
 */
export interface LeaseCommissionOverrideInput {
  type: 'percent' | 'fixed'
  ratePercent?: number // when type = percent
  amount?: number // major units when type = fixed; converted to minor in the API
}

export interface CreateLeaseRequest {
  propertyId: string
  unitId?: string // Required for multi-unit properties

  // Party — exactly one of the following (unified POST /leases orchestrator)
  renterId?: string // Mode A: existing renter
  newRenter?: NewRenterInput // Mode B: create the party inline
  prospectId?: string // Mode C: approved prospect

  landlordId?: string // Landlord/owner reference
  tenantId?: string // @deprecated Use renterId instead

  // Multi-party support
  parties?: AddLeasePartyRequest[] // Additional parties (co-renters, guarantors)
  sendPortalInvite?: boolean // Send portal invite on activation

  startDate: string
  endDate: string
  rentAmount: number
  securityDeposit: number
  depositCustody?: DepositCustody // How the deposit is held (defaults from amount)
  // First day the renter withholds the owner's tax from the rent (YYYY-MM-DD); absent = none.
  rentWithholdingFrom?: string
  paymentDay: number
  // Resolved cadence for display; the authoritative override travels in `settings`.
  paymentFrequency?: string
  // Per-lease cadence/mode override — { payment_profile: { basis, frequency, due_day } }.
  // Merged over the tenant/platform defaults by the backend LeaseSettingsResolver.
  settings?: {
    payment_profile?: {
      basis?: string
      frequency?: string
      due_day?: number
      first_payment?: { deposit_months?: number; prepaid_rent_months?: number }
    }
  }
  // Per-lease first-invoice inputs (negotiated per lease). Amounts are whole currency
  // units; buildCreateLeasePayload converts them and emits `settings.first_payment`.
  // `skip` marks a direct lease: no first invoice, billing starts with the first period.
  firstPayment?: {
    feeQuantities?: Record<string, number>
    feeAmounts?: Record<string, number>
    skip?: boolean
  }
  type: LeaseType
  // Residential regulatory track for the first-invoice composition
  // (enregistrement | legalisation). Optional; empty = config-resolved.
  compositionChoice?: string
  // Per-lease agency-commission override (the wizard's commission field deviating
  // from the engagement default). When set, the backend writes a lease-scope
  // commission rule so the resolver applies it to this lease's future rent.
  commissionOverride?: LeaseCommissionOverrideInput
  status?: LeaseStatus // Initial status (defaults to 'draft')
  terms: LeaseTerms
  fees?: RentalFees // Additional rental fees (one-time and recurring)
  renewalOptions?: LeaseRenewalOptions
  specialClauses?: string[]
  notes?: string
}

export interface UpdateLeaseRequest {
  rentAmount?: number
  endDate?: string
  terms?: Partial<LeaseTerms>
  fees?: RentalFees // Additional rental fees (one-time and recurring)
  renewalOptions?: LeaseRenewalOptions
  specialClauses?: string[]
  notes?: string
  status?: LeaseStatus
  /** Sets the renter's withholding period; null clears it. */
  rentWithholding?: RentWithholding | null
}

export interface LeaseFilters {
  propertyId?: string
  unitId?: string // Filter by specific unit
  renterId?: string // Filter by renter
  tenantId?: string // @deprecated Use renterId instead
  landlordId?: string // Filter by landlord
  status?: LeaseStatus | LeaseStatus[]
  type?: LeaseType
  startDateFrom?: string
  startDateTo?: string
  endDateFrom?: string
  endDateTo?: string
  rentMin?: number
  rentMax?: number
  expiringInDays?: number
  needsAttention?: boolean
  search?: string
  page?: number
  limit?: number
  sortBy?: 'startDate' | 'endDate' | 'rentAmount' | 'status' | 'createdAt'
  sortOrder?: 'asc' | 'desc'
}

export interface LeaseStatistics {
  total: number
  active: number
  draft: number
  pending: number
  expiringSoon: number
  expired: number
  terminated: number
  totalMonthlyRent: number
  averageRentAmount: number
  occupancyRate: number
  renewalRate: number
  averageLeaseDuration: number
}

export interface LeaseRenewalRequest {
  leaseId: string
  newEndDate: string
  newRentAmount?: number
  newTerms?: Partial<LeaseTerms>
  reason?: string
}

export interface LeaseTerminationRequest {
  leaseId: string
  terminationDate: string
  reason: 'mutual_agreement' | 'breach' | 'non_payment' | 'property_sale' | 'other'
  notes?: string
  finalInspectionDate?: string
  securityDepositReturn?: {
    amount: number
    deductions?: {
      reason: string
      amount: number
    }[]
  }
}

export interface RentAdjustmentRequest {
  leaseId: string
  newRentAmount: number
  effectiveDate: string
  reason: string
  notificationSent?: boolean
}

// Rental Fee Types
export type FeeType = 'one_time' | 'recurring'

export type RecurringFrequency = 'monthly' | 'quarterly' | 'annually'

export interface RentalFee {
  id?: string
  name: string
  description?: string
  amount: number
  currency?: string
  feeType: FeeType
  frequency?: RecurringFrequency
  refundable: boolean
  mandatory: boolean
  taxExempt?: boolean
  // One-time discount line (amount is entered positive; the backend applies it as a credit).
  discount?: boolean
}

export interface RentalFees {
  oneTimeFees: RentalFee[]
  recurringFees: RentalFee[]
}

export interface FeeCalculationSummary {
  monthlyRent: number
  recurringFeesTotal: number
  totalMonthly: number
  oneTimeFeesTotal: number
  securityDeposit: number
  moveInTotal: number
  currency: string
}

// =============================================================================
// Navigation Context Types (for bidirectional entity navigation)
// =============================================================================

/**
 * Context for navigating between related entities
 * Supports: Renter ↔ Lease ↔ Unit ↔ Property navigation
 */
export interface LeaseNavigationContext {
  /** The lease being viewed */
  leaseId: string
  leaseNumber?: string

  /** Property context */
  propertyId: string
  propertyName?: string
  propertyAddress?: string

  /** Unit context (for multi-unit properties) */
  unitId?: string
  unitNumber?: string

  /** Renter context */
  renterId?: string
  renterName?: string
  renterEmail?: string

  /** Navigation source for back button behavior */
  source?: 'property' | 'unit' | 'renter' | 'lease-list' | 'dashboard'
}

/**
 * Enhanced lease with navigation context populated
 */
export interface LeaseWithNavigation extends Lease {
  navigationContext: LeaseNavigationContext
}

// =============================================================================
// Dashboard Statistics Types
// =============================================================================

/**
 * Summary statistics for lease dashboard widgets
 */
export interface LeaseStatsSummary {
  /** Total lease counts by status */
  totalLeases: number
  activeLeases: number
  draftLeases: number
  expiringLeases: number // Within 30 days
  expiredLeases: number
  terminatedLeases: number

  /** Financial metrics */
  totalMonthlyRent: number
  averageRent: number
  currency: string

  /** Occupancy metrics */
  occupancyRate: number // Percentage

  /** Renewal metrics */
  renewalRate: number // Percentage of renewed leases

  /** Recent activity */
  leasesCreatedThisMonth: number
  leasesRenewedThisMonth: number
  leasesTerminatedThisMonth: number
}

/**
 * Expiring lease with days remaining and urgency level
 */
export interface ExpiringLease extends Lease {
  daysRemaining: number
  urgencyLevel: 'critical' | 'warning' | 'notice' // <7, <14, <30 days
}

/**
 * Recent renewal activity for dashboard widget
 */
export interface RecentRenewal {
  leaseId: string
  leaseNumber?: string
  propertyName: string
  unitNumber?: string
  renterName: string
  renewedAt: string
  newEndDate: string
  previousEndDate: string
  rentChange?: {
    previous: number
    current: number
    percentageChange: number
  }
}

// =============================================================================
// Enhanced Filter Types
// =============================================================================

/**
 * Extended filters for lease list with additional options
 */
export interface LeaseListFilters extends LeaseFilters {
  /** Quick filter presets */
  preset?: 'all' | 'active' | 'expiring-soon' | 'draft' | 'needs-attention'

  /** Include related entity data */
  includeProperty?: boolean
  includeUnit?: boolean
  includeRenter?: boolean

  /** Group by options */
  groupBy?: 'property' | 'status' | 'renter' | 'none'
}

/**
 * Pagination metadata for lease lists
 */
export interface LeasePaginationMeta {
  page: number
  pageSize: number
  totalItems: number
  totalPages: number
  hasNextPage: boolean
  hasPreviousPage: boolean
}

// =============================================================================
// Bulk Operation Types
// =============================================================================

/**
 * Result for a single lease in bulk operation
 */
export interface BulkUpdateStatusResult {
  leaseId: string
  success: boolean
  error?: string
}

/**
 * Response for bulk status update
 */
export interface BulkUpdateStatusResponse {
  results: BulkUpdateStatusResult[]
  successCount: number
  failureCount: number
}

// =============================================================================
// Lease Invoice Preview (Precompute before create)
// =============================================================================

export interface LeaseInvoicePreviewItem {
  description: string
  quantity: number
  unit_price: Money
  tax_rate?: number
  category?: string
  product_code?: string
}

// =============================================================================
// Lease Payment Summary
// =============================================================================

export interface LeasePaymentSummaryBreakdownCharge {
  name: string
  amount: number
}

export interface LeasePaymentSummaryBreakdown {
  base_rent: number
  recurring_charges: number
  total_monthly: number
  charges?: LeasePaymentSummaryBreakdownCharge[]
}

export interface LeasePaymentSummary {
  period: { from: string; to: string }
  total_due: number
  total_paid: number
  total_arrears: number
  total_penalties: number
  total_outstanding: number
  collection_rate: number
  payments_expected: number
  payments_received: number
  payments_overdue: number
  currency: string
  breakdown?: LeasePaymentSummaryBreakdown
}

export interface LeaseMonthlyInvoicePreview {
  lease_id: string
  property_id: string
  unit_id?: string
  renter_id?: string

  property_name?: string
  unit_number?: string
  renter_name?: string
  renter_email?: string
  renter_phone?: string

  month: string // YYYY-MM
  title: string
  due_date: string
  currency: string

  items: LeaseInvoicePreviewItem[]
  subtotal_amount: Money
  total_amount: Money
}

/** Period during which the renter withholds the owner's tax instalment from the rent (YYYY-MM-DD). */
export interface RentWithholding {
  from: string
  to?: string
}

/** The agency's country rule for renter withholding (GET /leases/withholding-rule). */
export interface RentWithholdingRule {
  fiscal_year: number
  renter_types: string[]
  lease_types: string[]
  /** The renter's tax number must be recorded before it withholds (country rule). */
  requires_renter_tax_number?: boolean
  rates: { rate_category: string; rate_bps: number }[]
  labels: Record<string, string>
  proofs: { code: string; labels: Record<string, string> }[]
}
