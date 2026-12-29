import { postalAddressToWire, type PostalAddress } from '@/utils/postalAddress'
import {
  createApiClient,
  handleApiResponse,
  buildQueryParams,
  uploadFiles,
  type MAAGIApiError,
} from './apiClient'
import type { AxiosInstance } from 'axios'
import type { ApiResponse, PaginatedResponse } from '@/types/api'
import type {
  Lease,
  LeaseStatus,
  LeaseType,
  LeaseTerms,
  LeaseDocument,
  LeasePayment,
  CreateLeaseRequest,
  UpdateLeaseRequest,
  LeaseFilters,
  LeaseStatistics,
  LeaseRenewalRequest,
  LeaseTerminationRequest,
  RentAdjustmentRequest,
  BulkUpdateStatusResponse,
  LeaseMonthlyInvoicePreview,
  LeasePaymentSummary,
  RentWithholding,
  RentWithholdingRule,
} from '@/types/lease'
import type {
  LeaseAmendment,
  CreateAmendmentRequest,
  UpdateAmendmentRequest,
  ApproveAmendmentRequest,
  RejectAmendmentRequest,
} from '@/types/amendment'
import type {
  LeaseTransfer,
  CreateTransferRequest,
  UpdateTransferRequest,
  RejectTransferRequest,
  OptOutRenewalRequest,
} from '@/types/transfer'

export interface LeaseListResponse {
  leases: Lease[]
  total: number
  page: number
  limit: number
  hasMore: boolean
}

import { fromMinorUnits, toMinorUnits, getDefaultCurrency } from '@/utils/currency'
import { toRFC3339 } from '@/utils/date'

/** The PATCH body of a withholding period: { from, to? } as RFC3339, or { from: null } to clear it. */
function rentWithholdingPayload(value: RentWithholding | null) {
  if (!value) return { from: null }
  return { from: toRFC3339(value.from), ...(value.to ? { to: toRFC3339(value.to) } : {}) }
}

/** Backend rent_withholding ({from, to} as RFC3339) to YYYY-MM-DD dates; undefined when none. */
function toRentWithholding(raw: { from?: string; to?: string } | null | undefined): RentWithholding | undefined {
  if (!raw?.from) return undefined
  return { from: raw.from.slice(0, 10), ...(raw.to ? { to: raw.to.slice(0, 10) } : {}) }
}

/**
 * Merge the per-lease cadence override (`settings.payment_profile`) with the first-invoice
 * inputs (`firstPayment` → `settings.first_payment`). Empty maps are omitted; `skip` is only
 * emitted when true. Returns undefined when there is nothing to send.
 */
export function buildLeaseSettings(
  leaseData: Pick<CreateLeaseRequest, 'settings' | 'firstPayment'>,
): Record<string, unknown> | undefined {
  const settings: Record<string, unknown> = { ...(leaseData.settings || {}) }
  const fp = leaseData.firstPayment
  if (fp) {
    const currency = getDefaultCurrency()
    const out: Record<string, unknown> = {}
    const quantities = Object.entries(fp.feeQuantities || {}).filter(([, v]) => v != null)
    if (quantities.length) out.fee_quantities = Object.fromEntries(quantities)
    const amounts = Object.entries(fp.feeAmounts || {}).filter(([, v]) => v != null)
    if (amounts.length) {
      out.fee_amounts = Object.fromEntries(amounts.map(([k, v]) => [k, toMinorUnits(v, currency)]))
    }
    if (fp.skip) out.skip = true
    if (Object.keys(out).length) settings.first_payment = out
  }
  return Object.keys(settings).length ? settings : undefined
}

/**
 * Build the backend (snake_case) create-lease payload from the FE CreateLeaseRequest.
 *
 * Shared by POST /leases (createLease) and the prospect `create_lease` transition
 * (prospectApi.transitionProspect → { action, lease: <this> }), so the operator's
 * create-lease wizard inputs map identically whichever entry point persists the lease.
 * Money fields are emitted as { amount: <minor units>, currency }.
 */
export function buildCreateLeasePayload(leaseData: CreateLeaseRequest): Record<string, unknown> {
  // Helper to convert YYYY-MM-DD to ISO8601 datetime string
  const toISODateTime = (dateStr: string): string => {
    if (!dateStr) return ''
    // If already has time component, return as-is
    if (dateStr.includes('T')) return dateStr
    // Convert YYYY-MM-DD to YYYY-MM-DDTHH:mm:ssZ
    return `${dateStr}T00:00:00Z`
  }

  // Calculate max occupants: primary renter (if assigned) + additional occupants
  // For draft leases without renter, default to 1
  const additionalOccupants = (leaseData.parties || []).filter((p) => p.isOccupant).length
  const maxOccupants = (leaseData.renterId ? 1 : 0) + additionalOccupants || 1 // Minimum 1

  // Transform frontend camelCase to backend snake_case format
  return {
    property_id: leaseData.propertyId,
    unit_id: leaseData.unitId || undefined,
    // Party — exactly one of these is set (unified POST /leases orchestrator).
    renter_id: leaseData.renterId || undefined, // Mode A / draft leases
    prospect_id: leaseData.prospectId || undefined, // Mode C: approved prospect
    new_renter: leaseData.newRenter
      ? {
          // Mode B: create the party inline
          renter_type: leaseData.newRenter.renterType,
          legal_form: leaseData.newRenter.legalForm || undefined,
          first_name: leaseData.newRenter.firstName || undefined,
          last_name: leaseData.newRenter.lastName || undefined,
          company_name: leaseData.newRenter.companyName || undefined,
          registration_number: leaseData.newRenter.registrationNumber || undefined,
          tax_number: leaseData.newRenter.taxNumber || undefined,
          contact_person_name: leaseData.newRenter.contactPersonName || undefined,
          salutation: leaseData.newRenter.salutation || undefined,
          email: leaseData.newRenter.email,
          phone: leaseData.newRenter.phone,
          secondary_phone: leaseData.newRenter.secondaryPhone || undefined,
          postal_address: leaseData.newRenter.postalAddress
            ? (() => {
                const wire = postalAddressToWire(leaseData.newRenter.postalAddress as PostalAddress)
                return 'fields' in wire ? wire : undefined
              })()
            : undefined,
          id_type: leaseData.newRenter.idType || undefined,
          id_number: leaseData.newRenter.idNumber || undefined,
        }
      : undefined,
    // Backend expects Money objects with amount in minor units (currency-aware)
    monthly_rent: {
      amount: toMinorUnits(leaseData.rentAmount || 0, getDefaultCurrency()),
      currency: getDefaultCurrency(),
    },
    security_deposit: {
      amount: toMinorUnits(leaseData.securityDeposit || 0, getDefaultCurrency()),
      currency: getDefaultCurrency(),
    },
    deposit_custody: leaseData.depositCustody || undefined,
    // Renter withholding: a null start clears it on a draft's terms; a new lease ignores it.
    rent_withholding: {
      from: leaseData.rentWithholdingFrom ? toISODateTime(leaseData.rentWithholdingFrom) : null,
    },
    // Per-lease cadence/mode override (merged over tenant/platform defaults by
    // the backend LeaseSettingsResolver). Sent as { payment_profile: {...} }.
    settings: buildLeaseSettings(leaseData),
    start_date: toISODateTime(leaseData.startDate),
    end_date: toISODateTime(leaseData.endDate),
    status: leaseData.status || 'draft',
    // Transform terms to backend lease_terms format
    lease_terms: leaseData.terms
      ? {
          payment_day: leaseData.paymentDay || 1,
          payment_frequency: 'monthly',
          grace_period_days: leaseData.terms.lateFeeGracePeriod || 5,
          auto_renewal: leaseData.terms.autoRenewal || false,
          termination_notice_days: leaseData.terms.noticePeriod || 30,
          pets_allowed: leaseData.terms.pets?.allowed || false,
          sublet_allowed: leaseData.terms.subletting?.allowed || false,
          renewable: leaseData.renewalOptions?.renewable || false,
          renewal_notice_period: leaseData.renewalOptions?.renewalNoticePeriod || 30,
          max_occupants: maxOccupants,
          security_deposit_refundable: true,
        }
      : {
          // Default lease terms if none provided
          payment_day: leaseData.paymentDay || 1,
          payment_frequency: 'monthly',
          grace_period_days: 5,
          max_occupants: maxOccupants,
          security_deposit_refundable: true,
        },
    // Transform rental conditions
    rental_conditions: leaseData.terms
      ? {
          utilities_included: leaseData.terms.utilities?.included || [],
          parking_spaces: leaseData.terms.parkingSpaces || 0,
          storage_included: leaseData.terms.storageUnit || false,
          // Include fees (one-time and recurring) in rental conditions
          fees: leaseData.fees
            ? {
                one_time_fees: (leaseData.fees.oneTimeFees || []).map((f) => ({
                  name: f.name,
                  amount: {
                    amount: toMinorUnits(f.amount, getDefaultCurrency()),
                    currency: getDefaultCurrency(),
                  },
                  fee_type: 'one_time',
                  frequency: f.frequency || '',
                  mandatory: f.mandatory ?? true,
                  refundable: f.refundable ?? false,
                  discount: f.discount ?? false,
                })),
                recurring_fees: (leaseData.fees.recurringFees || []).map((f) => ({
                  name: f.name,
                  amount: {
                    amount: toMinorUnits(f.amount, getDefaultCurrency()),
                    currency: getDefaultCurrency(),
                  },
                  fee_type: 'recurring',
                  frequency: f.frequency || 'monthly',
                  mandatory: f.mandatory ?? true,
                  refundable: false,
                  discount: f.discount ?? false,
                })),
              }
            : undefined,
        }
      : undefined,
    // Create-lease inputs (Deliverable A): lease type drives the first-invoice
    // composition; composition_choice selects the residential regulatory track;
    // commission_override records a per-lease agency-commission override (the
    // backend persists it as a lease-scope commission rule).
    lease_type: leaseData.type || undefined,
    composition_choice: leaseData.compositionChoice || undefined,
    commission_override: leaseData.commissionOverride
      ? {
          type: leaseData.commissionOverride.type,
          rate_percent:
            leaseData.commissionOverride.type === 'percent'
              ? leaseData.commissionOverride.ratePercent
              : undefined,
          amount:
            leaseData.commissionOverride.type === 'fixed'
              ? {
                  amount: toMinorUnits(
                    leaseData.commissionOverride.amount || 0,
                    getDefaultCurrency(),
                  ),
                  currency: getDefaultCurrency(),
                }
              : undefined,
        }
      : undefined,
  }
}

class LeaseApiService {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient({
      timeout: 15000,
    })
  }

  /**
   * Get the payment summary for a lease over a given period.
   */
  async getLeasePaymentSummary(
    leaseId: string,
    from?: string,
    to?: string,
  ): Promise<LeasePaymentSummary> {
    const params: Record<string, string> = {}
    if (from) params.from = from
    if (to) params.to = to
    const queryParams = buildQueryParams(params)
    const url = queryParams
      ? `/leases/${leaseId}/payment-summary?${queryParams}`
      : `/leases/${leaseId}/payment-summary`
    const response = await this.client.get<ApiResponse<LeasePaymentSummary>>(url)
    return handleApiResponse(response)
  }

  /**
   * Get a month-specific invoice preview for a lease (rent + monthly fees), without creating an invoice.
   */
  async getLeaseInvoicePreview(
    leaseId: string,
    month: string,
  ): Promise<LeaseMonthlyInvoicePreview> {
    const queryParams = buildQueryParams({ month })
    const response = await this.client.get<ApiResponse<LeaseMonthlyInvoicePreview>>(
      `/leases/${leaseId}/invoice-preview?${queryParams}`,
    )
    return handleApiResponse(response)
  }

  /**
   * The agency's country rule for renter withholding on a day (YYYY-MM-DD), or null when the country
   * has none.
   */
  async getRentWithholdingRule(date?: string): Promise<RentWithholdingRule | null> {
    const query = date ? `?${buildQueryParams({ date })}` : ''
    const response = await this.client.get<ApiResponse<{ available: boolean; rule?: RentWithholdingRule }>>(
      `/leases/withholding-rule${query}`,
    )
    const data = handleApiResponse(response)
    return data?.available && data.rule ? data.rule : null
  }

  /**
   * Get leases with filtering and pagination
   */
  async getLeases(filters?: LeaseFilters): Promise<LeaseListResponse> {
    try {
      // Map frontend filter names to the backend's generic query params
      // (GET /leases, op:value syntax — see
      // docs/proposals/api-simplification/generic-query-filtering.md).
      const backendParams: Record<string, any> = {}
      if (filters) {
        if (filters.page) backendParams.page = filters.page
        if (filters.limit) backendParams.page_size = filters.limit // Backend uses page_size
        if (filters.status) backendParams.status = filters.status
        if (filters.propertyId) backendParams.property_id = filters.propertyId
        if (filters.renterId) backendParams.renter_id = filters.renterId
        if (filters.search) backendParams.q = filters.search // free-text search
        // Expiring-soon / needs-attention presets (backend applies one shared
        // bounded 60-day predicate; keeps KPI ↔ filtered list in sync).
        if (filters.expiringInDays != null) backendParams.expiring_in_days = filters.expiringInDays
        if (filters.needsAttention) backendParams.needs_attention = true
        if (filters.sortBy) {
          // Backend sort fields are snake_case (start_date, rent_amount, …).
          const sortFieldMap: Record<string, string> = {
            startDate: 'start_date',
            endDate: 'end_date',
            rentAmount: 'rent_amount',
            status: 'status',
            createdAt: 'created_at',
          }
          const field = sortFieldMap[filters.sortBy] ?? filters.sortBy
          const dir = filters.sortOrder === 'asc' ? 'asc' : 'desc'
          backendParams.sort = `${field}:${dir}`
        }
      }
      const queryParams = buildQueryParams(backendParams)
      const response = await this.client.get(`/leases?${queryParams}`)

      // Handle the actual API response structure
      const apiResponse = response.data

      if (apiResponse.success && apiResponse.data) {
        const backendLeases = apiResponse.data.items || apiResponse.data.leases || []

        // Transform backend lease structure to frontend structure
        const transformedLeases: Lease[] = backendLeases.map((backendLease: any) => ({
          id: backendLease.id,
          leaseNumber: backendLease.lease_number,
          propertyId: backendLease.property_id,
          propertyName:
            backendLease.property_name ||
            backendLease.lease_number ||
            `#${backendLease.property_id?.slice(-6) || 'N/A'}`,
          propertyAddress: backendLease.property_address || '',
          unitId: backendLease.unit_id,
          engagementId: backendLease.engagement_id || undefined,
          unitNumber: backendLease.unit_number || '',
          renterId: backendLease.renter_id,
          renterName: backendLease.renter_name || '',
          renterSalutation: backendLease.renter_salutation || undefined,
          tenantId: backendLease.renter_id || backendLease.tenant_id,
          tenantName: backendLease.renter_name || '',
          tenantEmail: backendLease.renter_email || '',
          tenantPhone: backendLease.renter_phone || '',
          startDate: backendLease.start_date,
          endDate: backendLease.end_date,
          // Convert from minor units using currency-aware conversion
          rentAmount: fromMinorUnits(
            backendLease.monthly_rent?.amount || 0,
            backendLease.monthly_rent?.currency || getDefaultCurrency(),
          ),
          rentCurrency: backendLease.monthly_rent?.currency || getDefaultCurrency(),
          totalMonthlyCharges: backendLease.total_monthly_charges
            ? fromMinorUnits(
                backendLease.total_monthly_charges.amount || 0,
                backendLease.total_monthly_charges.currency || getDefaultCurrency(),
              )
            : undefined,
          recurringCharges: (backendLease.rental_conditions?.fees?.recurring_fees || []).map(
            (f: any) => ({
              name: f.name,
              amount: fromMinorUnits(
                f.amount?.amount || 0,
                f.amount?.currency || getDefaultCurrency(),
              ),
              frequency: f.frequency || 'monthly',
            }),
          ),
          securityDeposit: fromMinorUnits(
            backendLease.security_deposit?.amount || 0,
            backendLease.security_deposit?.currency || getDefaultCurrency(),
          ),
          // Cadence — prefer per-lease override (lease.settings.payment_profile)
          // over the legacy lease_terms fields. The cadence import writes to
          // settings.payment_profile but doesn't update lease_terms; without
          // this fallback the Info tab displays stale defaults.
          paymentDay:
            backendLease.settings?.payment_profile?.due_day ??
            backendLease.lease_terms?.payment_day ??
            1,
          paymentFrequency:
            backendLease.settings?.payment_profile?.frequency ||
            backendLease.lease_terms?.payment_frequency ||
            'monthly',
          // Pass the raw settings JSONB through so the Payments tab card
          // and the LeaseDetailView watcher can read the override directly.
          settings: backendLease.settings || null,
          status: backendLease.status as LeaseStatus,
          subStatus: backendLease.sub_status || undefined,
          // Resolved initial obligation (deposit + prepaid + fees, from tenant
          // config) + paid/outstanding/settled — drives the activation panel.
          initialObligation: backendLease.initial_obligation || undefined,
          depositCustody: backendLease.deposit_custody || undefined,
          rentWithholding: toRentWithholding(backendLease.rent_withholding),
          type: (backendLease.lease_type || 'residential') as LeaseType,
          terms: {
            duration: 12, // Default
            autoRenewal: backendLease.lease_terms?.auto_renewal || false,
            noticePeriod: backendLease.lease_terms?.termination_notice_days || 30,
            utilities: {
              included: backendLease.rental_conditions?.utilities_included || [],
              tenantResponsible: [],
            },
            maintenance: {
              landlordResponsible: [],
              tenantResponsible: [],
            },
            pets: {
              allowed: backendLease.lease_terms?.pets_allowed || false,
              deposit: 0,
              monthlyFee: 0,
            },
            subletting: {
              allowed: backendLease.lease_terms?.sublet_allowed || false,
              requiresApproval: true,
            },
            parkingSpaces: backendLease.rental_conditions?.parking_spaces || 0,
            storageUnit: backendLease.rental_conditions?.storage_included || false,
          },
          documents: [],
          payments: [],
          renewalOptions: {
            renewable: backendLease.lease_terms?.renewable || false,
            renewalNoticePeriod: backendLease.lease_terms?.renewal_notice_period || 30,
          },
          specialClauses: [],
          notes: '',
          createdBy: backendLease.created_by,
          createdAt: backendLease.created_at,
          updatedAt: backendLease.updated_at,
        }))

        return {
          leases: transformedLeases,
          total: apiResponse.data.total || transformedLeases.length,
          page: apiResponse.data.page || 1,
          limit: apiResponse.data.page_size || 10,
          hasMore: transformedLeases.length >= (apiResponse.data.page_size || 10),
        }
      } else {
        console.warn('Unexpected API response structure, falling back to mock data')
        return this.getMockLeases(filters)
      }
    } catch (error: any) {
      console.warn('Leases API call failed, returning mock data for demo:', error.message)
      return this.getMockLeases(filters)
    }
  }

  /**
   * Get a single lease by ID
   */
  async getLease(id: string): Promise<Lease> {
    try {
      const response = await this.client.get(`/leases/${id}`)
      const apiResponse = response.data

      if (apiResponse.success && apiResponse.data) {
        // Single lease endpoint wraps data in data.lease
        const backendLease = apiResponse.data.lease || apiResponse.data

        // Transform backend lease structure to frontend structure (same as getLeases)
        return {
          id: backendLease.id,
          leaseNumber: backendLease.lease_number,
          billingMode: backendLease.billing_mode || undefined,
          propertyId: backendLease.property_id,
          propertyName: backendLease.property_name || '', // Don't use lease_number as fallback
          propertyAddress: backendLease.property_address || '',
          unitId: backendLease.unit_id,
          engagementId: backendLease.engagement_id || undefined,
          unitNumber: backendLease.unit_number || '',
          renterId: backendLease.renter_id,
          renterName: backendLease.renter_name || '',
          renterSalutation: backendLease.renter_salutation || undefined,
          tenantId: backendLease.renter_id || backendLease.tenant_id,
          tenantName: backendLease.renter_name || '',
          tenantEmail: backendLease.renter_email || '',
          tenantPhone: backendLease.renter_phone || '',
          startDate: backendLease.start_date,
          endDate: backendLease.end_date,
          // Convert from minor units using currency-aware conversion
          rentAmount: fromMinorUnits(
            backendLease.monthly_rent?.amount || 0,
            backendLease.monthly_rent?.currency || getDefaultCurrency(),
          ),
          rentCurrency: backendLease.monthly_rent?.currency || getDefaultCurrency(),
          totalMonthlyCharges: backendLease.total_monthly_charges
            ? fromMinorUnits(
                backendLease.total_monthly_charges.amount || 0,
                backendLease.total_monthly_charges.currency || getDefaultCurrency(),
              )
            : undefined,
          recurringCharges: (backendLease.rental_conditions?.fees?.recurring_fees || []).map(
            (f: any) => ({
              name: f.name,
              amount: fromMinorUnits(
                f.amount?.amount || 0,
                f.amount?.currency || getDefaultCurrency(),
              ),
              frequency: f.frequency || 'monthly',
            }),
          ),
          securityDeposit: fromMinorUnits(
            backendLease.security_deposit?.amount || 0,
            backendLease.security_deposit?.currency || getDefaultCurrency(),
          ),
          // Cadence — prefer per-lease override (lease.settings.payment_profile)
          // over the legacy lease_terms fields. The cadence import writes to
          // settings.payment_profile but doesn't update lease_terms; without
          // this fallback the Info tab displays stale defaults.
          paymentDay:
            backendLease.settings?.payment_profile?.due_day ??
            backendLease.lease_terms?.payment_day ??
            1,
          paymentFrequency:
            backendLease.settings?.payment_profile?.frequency ||
            backendLease.lease_terms?.payment_frequency ||
            'monthly',
          // Pass the raw settings JSONB through so the Payments tab card
          // and the LeaseDetailView watcher can read the override directly.
          settings: backendLease.settings || null,
          status: backendLease.status as LeaseStatus,
          subStatus: backendLease.sub_status || undefined,
          // Resolved initial obligation (deposit + prepaid + fees, from tenant
          // config) + paid/outstanding/settled — drives the activation panel.
          initialObligation: backendLease.initial_obligation || undefined,
          depositCustody: backendLease.deposit_custody || undefined,
          rentWithholding: toRentWithholding(backendLease.rent_withholding),
          type: (backendLease.lease_type || 'residential') as LeaseType,
          terms: {
            duration: 12,
            autoRenewal: backendLease.lease_terms?.auto_renewal || false,
            noticePeriod: backendLease.lease_terms?.termination_notice_days || 30,
            utilities: {
              included: backendLease.rental_conditions?.utilities_included || [],
              tenantResponsible: [],
            },
            maintenance: {
              landlordResponsible: [],
              tenantResponsible: [],
            },
            pets: {
              allowed: backendLease.lease_terms?.pets_allowed || false,
              deposit: 0,
              monthlyFee: 0,
            },
            subletting: {
              allowed: backendLease.lease_terms?.sublet_allowed || false,
              requiresApproval: true,
            },
            parkingSpaces: backendLease.rental_conditions?.parking_spaces || 0,
            storageUnit: backendLease.rental_conditions?.storage_included || false,
          },
          documents: [],
          payments: [],
          renewalOptions: {
            renewable: backendLease.lease_terms?.renewable || false,
            renewalNoticePeriod: backendLease.lease_terms?.renewal_notice_period || 30,
          },
          specialClauses: [],
          notes: '',
          createdBy: backendLease.created_by,
          createdAt: backendLease.created_at,
          updatedAt: backendLease.updated_at,
        }
      }

      throw new Error('Invalid API response structure')
    } catch (error: any) {
      console.error('Lease API call failed:', error.message)
      throw error // Don't fallback to mock data - let the error bubble up
    }
  }

  /**
   * Create a new lease
   */
  async createLease(leaseData: CreateLeaseRequest): Promise<Lease> {
    const backendPayload = buildCreateLeasePayload(leaseData)

    try {
      const response = await this.client.post<ApiResponse<any>>('/leases', backendPayload)
      const apiResponse = response.data

      if (apiResponse.success && apiResponse.data) {
        const backendLease = apiResponse.data.lease || apiResponse.data
        // Transform response back to frontend format
        return {
          id: backendLease.id,
          leaseNumber: backendLease.lease_number,
          propertyId: backendLease.property_id,
          propertyName: backendLease.property_name || '',
          propertyAddress: backendLease.property_address || '',
          unitId: backendLease.unit_id,
          engagementId: backendLease.engagement_id || undefined,
          unitNumber: backendLease.unit_number || '',
          renterId: backendLease.renter_id,
          renterName: backendLease.renter_name || '',
          renterSalutation: backendLease.renter_salutation || undefined,
          tenantId: backendLease.renter_id || backendLease.tenant_id,
          tenantName: backendLease.renter_name || '',
          tenantEmail: backendLease.renter_email || '',
          tenantPhone: backendLease.renter_phone || '',
          startDate: backendLease.start_date,
          endDate: backendLease.end_date,
          rentAmount: fromMinorUnits(
            backendLease.monthly_rent?.amount || 0,
            backendLease.monthly_rent?.currency || getDefaultCurrency(),
          ),
          rentCurrency: backendLease.monthly_rent?.currency || getDefaultCurrency(),
          securityDeposit: fromMinorUnits(
            backendLease.security_deposit?.amount || 0,
            backendLease.security_deposit?.currency || getDefaultCurrency(),
          ),
          // Cadence — prefer per-lease override (lease.settings.payment_profile)
          // over the legacy lease_terms fields. The cadence import writes to
          // settings.payment_profile but doesn't update lease_terms; without
          // this fallback the Info tab displays stale defaults.
          paymentDay:
            backendLease.settings?.payment_profile?.due_day ??
            backendLease.lease_terms?.payment_day ??
            1,
          paymentFrequency:
            backendLease.settings?.payment_profile?.frequency ||
            backendLease.lease_terms?.payment_frequency ||
            'monthly',
          // Pass the raw settings JSONB through so the Payments tab card
          // and the LeaseDetailView watcher can read the override directly.
          settings: backendLease.settings || null,
          status: backendLease.status as LeaseStatus,
          type: (backendLease.lease_type || leaseData.type || 'residential') as LeaseType,
          terms: leaseData.terms || {
            duration: 12,
            autoRenewal: false,
            noticePeriod: 30,
            utilities: { included: [], tenantResponsible: [] },
            maintenance: { landlordResponsible: [], tenantResponsible: [] },
            pets: { allowed: false },
            subletting: { allowed: false, requiresApproval: true },
          },
          documents: [],
          payments: [],
          createdBy: backendLease.created_by,
          createdAt: backendLease.created_at,
          updatedAt: backendLease.updated_at,
        }
      }

      throw new Error('Invalid API response structure')
    } catch (error: any) {
      // Don't silently swallow errors - propagate them
      console.error('Create lease API call failed:', error.message)
      throw error
    }
  }

  /**
   * Update an existing lease
   */
  async updateLease(
    id: string,
    updates: UpdateLeaseRequest | Partial<CreateLeaseRequest>,
  ): Promise<Lease> {
    try {
      // PATCH /leases/:id — the new partial-update endpoint that
      // actually persists every field sent. The legacy PUT silently dropped
      // most fields (start_date, end_date, monthly_rent, property/unit/renter
      // IDs, etc.) — see F6 in docs/implementation/agency/workflows/
      // temporal-io-pilot/FOLLOW-UPS.md. PUT is deprecated; sunset 2026-08-07.
      //
      // The backend's PATCH body is snake_case per CLAUDE-API-GUIDELINES;
      // money fields are { amount: <minor units>, currency }. This adapter
      // bridges the FE's camelCase form shape to that contract. Only fields
      // present in the input are forwarded — undefined fields are left
      // alone server-side (PATCH semantics).
      const src = updates as Record<string, any>
      const currency = getDefaultCurrency()
      const backendPayload: Record<string, any> = {}

      // Identity edits
      if (src.propertyId !== undefined) backendPayload.property_id = src.propertyId
      if (src.unitId !== undefined) backendPayload.unit_id = src.unitId
      if (src.renterId !== undefined) backendPayload.renter_id = src.renterId

      // Financial terms — convert to Money struct shape
      if (src.rentAmount !== undefined) {
        backendPayload.monthly_rent = { amount: toMinorUnits(src.rentAmount, currency), currency }
      }
      if (src.securityDeposit !== undefined) {
        backendPayload.security_deposit = {
          amount: toMinorUnits(src.securityDeposit, currency),
          currency,
        }
      }

      // Dates — Go's time.Time JSON unmarshal requires full RFC3339
      // (`2026-06-07T00:00:00Z`). HTML date inputs emit `YYYY-MM-DD` only;
      // normalise here so callers can pass either form.
      if (src.startDate !== undefined) backendPayload.start_date = toRFC3339(src.startDate)
      if (src.endDate !== undefined) backendPayload.end_date = toRFC3339(src.endDate)
      if (src.moveInDate !== undefined) backendPayload.move_in_date = toRFC3339(src.moveInDate)

      // Classification + portal
      if (src.type !== undefined) backendPayload.lease_type = src.type
      // Renter withholding: { from, to? } sets it, null clears it.
      if (src.rentWithholding !== undefined) {
        backendPayload.rent_withholding = rentWithholdingPayload(src.rentWithholding)
      }
      if (src.sendPortalInvite !== undefined)
        backendPayload.send_portal_invite = src.sendPortalInvite

      // Document references
      if (src.contractUrl !== undefined) backendPayload.contract_url = src.contractUrl

      // Complex sub-objects
      if (src.terms !== undefined) backendPayload.lease_terms = src.terms
      if (src.settings !== undefined) backendPayload.settings = src.settings

      // Fees → rental_conditions.fees (preserves the existing transformation)
      if (src.fees) {
        const feesPayload = {
          one_time_fees: (src.fees.oneTimeFees || []).map((f: any) => ({
            name: f.name,
            amount: { amount: toMinorUnits(f.amount, currency), currency },
            fee_type: 'one_time',
            frequency: f.frequency || '',
            mandatory: f.mandatory ?? true,
            refundable: f.refundable ?? false,
          })),
          recurring_fees: (src.fees.recurringFees || []).map((f: any) => ({
            name: f.name,
            amount: { amount: toMinorUnits(f.amount, currency), currency },
            fee_type: 'recurring',
            frequency: f.frequency || 'monthly',
            mandatory: f.mandatory ?? true,
            refundable: false,
          })),
        }
        backendPayload.rental_conditions = {
          ...(src.rental_conditions || {}),
          fees: feesPayload,
        }
      } else if (src.rental_conditions !== undefined) {
        backendPayload.rental_conditions = src.rental_conditions
      }

      // Status changes deliberately NOT forwarded via PATCH — they go
      // through the per-action transition endpoints (sign / activate /
      // terminate / cancel / renew) so the proper domain gates fire.
      // The bulk-status endpoint also routes through those service methods.
      // If the caller sent `status`, ignore it silently rather than
      // surfacing a 400 — keeps the wizard's existing "save draft" flow
      // working without callers needing to strip the field.

      const response = await this.client.patch<ApiResponse<Lease>>(`/leases/${id}`, backendPayload)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Update lease API call failed, returning mock data for demo:', error.message)
      return this.getMockLease(id)
    }
  }

  /**
   * Set (or, with null, clear) the renter's withholding period. Unlike updateLease, a refusal is thrown
   * so the caller can show why (rental.lease.withholding_not_allowed / _dates_invalid).
   */
  async setRentWithholding(id: string, value: RentWithholding | null): Promise<Lease> {
    const response = await this.client.patch<ApiResponse<Lease>>(`/leases/${id}`, {
      rent_withholding: rentWithholdingPayload(value),
    })
    return handleApiResponse(response)
  }

  /**
   * Delete a lease
   */
  async deleteLease(id: string): Promise<void> {
    try {
      const response = await this.client.delete<ApiResponse<void>>(`/leases/${id}`)
      handleApiResponse(response)
    } catch (error: any) {
      if (error instanceof Error) {
        throw error
      }
      throw new Error('Failed to delete lease')
    }
  }

  /**
   * Sign a lease — F7 Phase 2 PATCH-on-action.
   *
   * Records the signed contract URL and transitions the lease into
   * "pending" status. The signature itself happens out-of-band
   * (DocuSign, paper, etc.) — this just attaches the URL of the signed
   * artefact so the activation gate can verify on the next step.
   */
  async signLease(
    leaseId: string,
    signedContractUrl: string,
    currency: string = getDefaultCurrency(),
  ): Promise<Lease> {
    void currency // reserved for future actions that need it
    const response = await this.client.patch<ApiResponse<Lease>>(`/leases/${leaseId}`, {
      action: 'sign',
      signed_contract_url: signedContractUrl,
    })
    return handleApiResponse(response)
  }

  /**
   * Activate a signed lease — PATCH-on-action (draft/pending → active). The backend
   * gate returns 409 LEASE_FIRST_PAYMENT_NOT_COLLECTED when the initial obligation
   * hasn't been collected; callers can detect it via isFirstPaymentRequiredError().
   */
  async activateLease(leaseId: string): Promise<Lease> {
    const response = await this.client.patch<ApiResponse<Lease>>(`/leases/${leaseId}`, {
      action: 'activate',
    })
    return handleApiResponse(response)
  }

  /**
   * Renew a lease — F7 Phase 2 PATCH-on-action.
   */
  async renewLease(
    renewalData: LeaseRenewalRequest,
    currency: string = getDefaultCurrency(),
  ): Promise<Lease> {
    const body: Record<string, unknown> = {
      action: 'renew',
      new_end_date: toRFC3339(renewalData.newEndDate),
    }
    if (renewalData.newRentAmount !== undefined) {
      body.new_monthly_rent = { amount: renewalData.newRentAmount, currency }
    }
    if (renewalData.reason) {
      body.reason = renewalData.reason
    }
    // newTerms (Partial<LeaseTerms>) is not yet wired — backend expects
    // a full LeaseTerms shape via updated_terms. Tracked for follow-up.
    try {
      const response = await this.client.patch<ApiResponse<Lease>>(
        `/leases/${renewalData.leaseId}`,
        body,
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Renew lease API call failed, returning mock data for demo:', error.message)
      return this.getMockLease(renewalData.leaseId)
    }
  }

  /**
   * Terminate a lease — F7 Phase 2 PATCH-on-action.
   */
  async terminateLease(terminationData: LeaseTerminationRequest): Promise<Lease> {
    const body: Record<string, unknown> = {
      action: 'terminate',
      reason: terminationData.reason,
      termination_date: toRFC3339(terminationData.terminationDate),
    }
    try {
      const response = await this.client.patch<ApiResponse<Lease>>(
        `/leases/${terminationData.leaseId}`,
        body,
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Terminate lease API call failed, returning mock data for demo:', error.message)
      return this.getMockLease(terminationData.leaseId)
    }
  }

  /**
   * Get available workflow transitions for a lease
   */
  async getAvailableTransitions(
    leaseId: string,
  ): Promise<{ current_status: string; workflow_type: string; transitions: string[] }> {
    const response = await this.client.get(`/leases/${leaseId}/transitions`)
    const data = response.data.data
    // Backend returns available_actions; normalize to transitions for composable compatibility
    return {
      current_status: data.current_status,
      workflow_type: data.workflow_type ?? 'lease_lifecycle',
      transitions: data.available_actions ?? data.transitions ?? [],
    }
  }

  /**
   * Execute a workflow transition on a lease
   */
  async transitionLease(
    leaseId: string,
    data: {
      action: string
      reason?: string
      termination_date?: string
      notice_days?: number
      new_end_date?: string
    },
  ): Promise<Lease> {
    const response = await this.client.post<ApiResponse<Lease>>(
      `/leases/${leaseId}/transition`,
      data,
    )
    return handleApiResponse(response)
  }

  /**
   * Adjust rent for a lease
   */
  async adjustRent(adjustmentData: RentAdjustmentRequest): Promise<Lease> {
    try {
      const response = await this.client.post<ApiResponse<Lease>>(
        `/leases/${adjustmentData.leaseId}/adjust-rent`,
        adjustmentData,
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Adjust rent API call failed, returning mock data for demo:', error.message)
      return this.getMockLease(adjustmentData.leaseId)
    }
  }

  /**
   * Bulk update status for multiple leases
   */
  async bulkUpdateStatus(
    leaseIds: string[],
    status: LeaseStatus,
  ): Promise<BulkUpdateStatusResponse> {
    try {
      // Backend response uses snake_case, we need to transform to camelCase
      interface BackendBulkResponse {
        results: Array<{
          lease_id: string
          success: boolean
          error?: string
        }>
        success_count: number
        failure_count: number
      }

      const response = await this.client.post<ApiResponse<BackendBulkResponse>>(
        '/leases/bulk/status',
        { lease_ids: leaseIds, status },
      )
      const backendData = handleApiResponse(response)

      // Transform snake_case to camelCase
      return {
        results: backendData.results.map((r) => ({
          leaseId: r.lease_id,
          success: r.success,
          error: r.error,
        })),
        successCount: backendData.success_count,
        failureCount: backendData.failure_count,
      }
    } catch (error: any) {
      console.error('Bulk update status API call failed:', error.message)
      throw error
    }
  }

  /**
   * Upload lease documents
   */
  async uploadLeaseDocuments(
    leaseId: string,
    files: File[],
    onProgress?: (progress: { loaded: number; total: number; percentage: number }) => void,
  ): Promise<LeaseDocument[]> {
    try {
      const response = await uploadFiles(this.client, `/leases/${leaseId}/documents`, files, {
        allowedTypes: [
          'application/pdf',
          'image/jpeg',
          'image/png',
          'application/msword',
          'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
        ],
        maxSize: 10 * 1024 * 1024, // 10MB
        onProgress,
      })
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Upload documents API call failed, returning mock data for demo:', error.message)
      return this.getMockDocuments(leaseId)
    }
  }

  /**
   * Delete a lease document
   */
  async deleteLeaseDocument(leaseId: string, documentId: string): Promise<void> {
    try {
      const response = await this.client.delete<ApiResponse<void>>(
        `/leases/${leaseId}/documents/${documentId}`,
      )
      handleApiResponse(response)
    } catch (error: any) {
      console.warn('Delete document API call failed:', error.message)
    }
  }

  /**
   * Get lease payments
   */
  async getLeasePayments(leaseId: string): Promise<LeasePayment[]> {
    try {
      const response = await this.client.get<ApiResponse<LeasePayment[]>>(
        `/leases/${leaseId}/payments`,
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get payments API call failed, returning mock data for demo:', error.message)
      return this.getMockPayments(leaseId)
    }
  }

  /**
   * Get lease statistics - computed from actual lease data
   */
  async getLeaseStatistics(): Promise<LeaseStatistics> {
    try {
      // Authoritative, tenant-wide counts from GET /leases/stats — one query,
      // one shared 60-day expiring predicate (matches the Expiring Soon / Needs
      // Attention filters exactly). Replaces the old paginate-every-lease approach
      // that disagreed with the backend (e.g. KPI 24 vs stats 42).
      const response = await this.client.get('/leases/stats')
      const s = (response.data?.data ?? response.data ?? {}) as {
        total?: number
        active?: number
        draft?: number
        expiring_soon?: number
        expired?: number
        terminated?: number
        total_monthly_rent?: number
      }

      const total = s.total ?? 0
      const active = s.active ?? 0
      const totalMonthlyRent = fromMinorUnits(s.total_monthly_rent ?? 0, getDefaultCurrency())
      // Not occupancy (that is units-based, from the KPI dashboard): kept only as
      // the share of leases that are active, for callers that still read it.
      const occupancyRate = total > 0 ? Math.round((active / total) * 100 * 10) / 10 : 0

      return {
        total,
        active,
        draft: s.draft ?? 0,
        pending: 0,
        expiringSoon: s.expiring_soon ?? 0,
        expired: s.expired ?? 0,
        terminated: s.terminated ?? 0,
        totalMonthlyRent,
        averageRentAmount: active > 0 ? Math.round(totalMonthlyRent / active) : 0,
        occupancyRate,
        renewalRate: 0, // needs historical renewal data
        averageLeaseDuration: 12,
      }
    } catch (error: any) {
      console.error('Failed to fetch lease statistics:', error.message)
      // Return zeros instead of mock data
      return {
        total: 0,
        active: 0,
        draft: 0,
        pending: 0,
        expiringSoon: 0,
        expired: 0,
        terminated: 0,
        totalMonthlyRent: 0,
        averageRentAmount: 0,
        occupancyRate: 0,
        renewalRate: 0,
        averageLeaseDuration: 0,
      }
    }
  }

  /**
   * Get expiring leases - filtered from actual lease data
   */
  async getExpiringLeases(daysAhead: number = 30): Promise<Lease[]> {
    try {
      // Use the backend expiring_in_days filter (active AND end_date within N days,
      // bounded server-side). The old approach only scanned the first 100 active
      // leases client-side, so expiring leases beyond page 1 were missed.
      const response = await this.getLeases({
        expiringInDays: daysAhead,
        limit: 100,
        sortBy: 'endDate',
        sortOrder: 'asc',
      })
      return response.leases
    } catch (error: any) {
      console.error('Failed to get expiring leases:', error.message)
      return []
    }
  }

  /**
   * Send lease renewal reminder
   */
  async sendRenewalReminder(leaseId: string): Promise<void> {
    try {
      const response = await this.client.post<ApiResponse<void>>(
        `/leases/${leaseId}/send-renewal-reminder`,
      )
      handleApiResponse(response)
    } catch (error: any) {
      console.warn('Send reminder API call failed:', error.message)
    }
  }

  /**
   * Generate lease agreement PDF
   */
  async generateLeaseAgreement(leaseId: string): Promise<Blob> {
    try {
      const response = await this.client.get(`/leases/${leaseId}/generate-agreement`, {
        responseType: 'blob',
      })
      return response.data
    } catch (error: any) {
      console.warn('Generate agreement API call failed:', error.message)
      // Return mock PDF blob
      return new Blob(['Mock Lease Agreement'], { type: 'application/pdf' })
    }
  }

  // ─── Amendment API Methods ───

  private transformAmendment(raw: any): LeaseAmendment {
    return {
      id: raw.id,
      leaseId: raw.lease_id,
      tenantId: raw.tenant_id,
      amendmentNumber: raw.amendment_number,
      effectiveDate: raw.effective_date,
      description: raw.description,
      amendmentType: raw.amendment_type,
      previousRent: raw.previous_rent
        ? {
            amount: fromMinorUnits(raw.previous_rent.amount, raw.previous_rent.currency),
            currency: raw.previous_rent.currency,
          }
        : undefined,
      newRent: raw.new_rent
        ? {
            amount: fromMinorUnits(raw.new_rent.amount, raw.new_rent.currency),
            currency: raw.new_rent.currency,
          }
        : undefined,
      previousEndDate: raw.previous_end_date,
      newEndDate: raw.new_end_date,
      termChanges: raw.term_changes,
      status: raw.status,
      approvedBy: raw.approved_by,
      approvedAt: raw.approved_at,
      rejectedBy: raw.rejected_by,
      rejectedAt: raw.rejected_at,
      rejectionReason: raw.rejection_reason,
      signedContractUrl: raw.signed_contract_url,
      createdBy: raw.created_by,
      updatedBy: raw.updated_by,
      createdAt: raw.created_at,
      updatedAt: raw.updated_at,
      version: raw.version || 0,
    }
  }

  async createAmendment(leaseId: string, req: CreateAmendmentRequest): Promise<LeaseAmendment> {
    const payload: any = {
      amendment_type: req.amendmentType,
      effective_date: req.effectiveDate,
      description: req.description,
    }
    if (req.newRent) {
      payload.new_rent = {
        amount: toMinorUnits(req.newRent.amount, req.newRent.currency),
        currency: req.newRent.currency,
      }
    }
    if (req.newEndDate) {
      payload.new_end_date = req.newEndDate
    }
    if (req.termChanges) {
      payload.term_changes = req.termChanges
    }
    const response = await this.client.post(`/leases/${leaseId}/amendments`, payload)
    const data = response.data?.data?.amendment || response.data?.data
    return this.transformAmendment(data)
  }

  async listAmendments(leaseId: string): Promise<LeaseAmendment[]> {
    const response = await this.client.get(`/leases/${leaseId}/amendments`)
    const items = response.data?.data?.amendments || response.data?.data || []
    return items.map((raw: any) => this.transformAmendment(raw))
  }

  async getAmendment(leaseId: string, amendmentId: string): Promise<LeaseAmendment> {
    const response = await this.client.get(`/leases/${leaseId}/amendments/${amendmentId}`)
    const data = response.data?.data?.amendment || response.data?.data
    return this.transformAmendment(data)
  }

  async updateAmendment(
    leaseId: string,
    amendmentId: string,
    req: UpdateAmendmentRequest,
  ): Promise<LeaseAmendment> {
    const payload: any = {}
    if (req.description !== undefined) payload.description = req.description
    if (req.effectiveDate !== undefined) payload.effective_date = req.effectiveDate
    if (req.newRent) {
      payload.new_rent = {
        amount: toMinorUnits(req.newRent.amount, req.newRent.currency),
        currency: req.newRent.currency,
      }
    }
    if (req.newEndDate !== undefined) payload.new_end_date = req.newEndDate
    if (req.termChanges !== undefined) payload.term_changes = req.termChanges
    if (req.signedContractUrl !== undefined) payload.signed_contract_url = req.signedContractUrl
    const response = await this.client.patch(
      `/leases/${leaseId}/amendments/${amendmentId}`,
      payload,
    )
    const data = response.data?.data?.amendment || response.data?.data
    return this.transformAmendment(data)
  }

  async approveAmendment(
    leaseId: string,
    amendmentId: string,
    req?: ApproveAmendmentRequest,
  ): Promise<LeaseAmendment> {
    const payload: any = {}
    if (req?.signedContractUrl) payload.signed_contract_url = req.signedContractUrl
    const response = await this.client.post(
      `/leases/${leaseId}/amendments/${amendmentId}/approve`,
      payload,
    )
    const data = response.data?.data?.amendment || response.data?.data
    return this.transformAmendment(data)
  }

  async rejectAmendment(
    leaseId: string,
    amendmentId: string,
    req: RejectAmendmentRequest,
  ): Promise<LeaseAmendment> {
    const response = await this.client.post(`/leases/${leaseId}/amendments/${amendmentId}/reject`, {
      reason: req.reason,
    })
    const data = response.data?.data?.amendment || response.data?.data
    return this.transformAmendment(data)
  }

  // ─── Transfer API Methods ───

  private transformTransfer(raw: any): LeaseTransfer {
    return {
      id: raw.id,
      leaseId: raw.lease_id,
      tenantId: raw.tenant_id,
      fromRenterId: raw.from_renter_id,
      toRenterId: raw.to_renter_id,
      transferNumber: raw.transfer_number,
      transferType: raw.transfer_type,
      status: raw.status,
      effectiveDate: raw.effective_date,
      description: raw.description,
      depositAction: raw.deposit_action,
      newMonthlyRent: raw.new_monthly_rent
        ? {
            amount: fromMinorUnits(raw.new_monthly_rent.amount, raw.new_monthly_rent.currency),
            currency: raw.new_monthly_rent.currency,
          }
        : undefined,
      transferFee: raw.transfer_fee
        ? {
            amount: fromMinorUnits(raw.transfer_fee.amount, raw.transfer_fee.currency),
            currency: raw.transfer_fee.currency,
          }
        : undefined,
      approvedBy: raw.approved_by,
      approvedAt: raw.approved_at,
      rejectedBy: raw.rejected_by,
      rejectedAt: raw.rejected_at,
      rejectionReason: raw.rejection_reason,
      completedAt: raw.completed_at,
      signedContractUrl: raw.signed_contract_url,
      createdBy: raw.created_by,
      updatedBy: raw.updated_by,
      createdAt: raw.created_at,
      updatedAt: raw.updated_at,
      version: raw.version || 0,
    }
  }

  async createTransfer(leaseId: string, req: CreateTransferRequest): Promise<LeaseTransfer> {
    const payload: any = {
      to_renter_id: req.toRenterId,
      transfer_type: req.transferType,
      effective_date: req.effectiveDate,
      description: req.description,
    }
    if (req.depositAction) payload.deposit_action = req.depositAction
    if (req.newMonthlyRent) {
      payload.new_monthly_rent = {
        amount: toMinorUnits(req.newMonthlyRent.amount, req.newMonthlyRent.currency),
        currency: req.newMonthlyRent.currency,
      }
    }
    if (req.transferFee) {
      payload.transfer_fee = {
        amount: toMinorUnits(req.transferFee.amount, req.transferFee.currency),
        currency: req.transferFee.currency,
      }
    }
    const response = await this.client.post(`/leases/${leaseId}/transfers`, payload)
    const data = response.data?.data?.transfer || response.data?.data
    return this.transformTransfer(data)
  }

  async listTransfers(leaseId: string): Promise<LeaseTransfer[]> {
    const response = await this.client.get(`/leases/${leaseId}/transfers`)
    const items = response.data?.data?.transfers || response.data?.data || []
    return items.map((raw: any) => this.transformTransfer(raw))
  }

  async getTransfer(leaseId: string, transferId: string): Promise<LeaseTransfer> {
    const response = await this.client.get(`/leases/${leaseId}/transfers/${transferId}`)
    const data = response.data?.data?.transfer || response.data?.data
    return this.transformTransfer(data)
  }

  async updateTransfer(
    leaseId: string,
    transferId: string,
    req: UpdateTransferRequest,
  ): Promise<LeaseTransfer> {
    const payload: any = {}
    if (req.description !== undefined) payload.description = req.description
    if (req.effectiveDate !== undefined) payload.effective_date = req.effectiveDate
    if (req.depositAction !== undefined) payload.deposit_action = req.depositAction
    if (req.newMonthlyRent) {
      payload.new_monthly_rent = {
        amount: toMinorUnits(req.newMonthlyRent.amount, req.newMonthlyRent.currency),
        currency: req.newMonthlyRent.currency,
      }
    }
    if (req.transferFee) {
      payload.transfer_fee = {
        amount: toMinorUnits(req.transferFee.amount, req.transferFee.currency),
        currency: req.transferFee.currency,
      }
    }
    if (req.signedContractUrl !== undefined) payload.signed_contract_url = req.signedContractUrl
    const response = await this.client.patch(`/leases/${leaseId}/transfers/${transferId}`, payload)
    const data = response.data?.data?.transfer || response.data?.data
    return this.transformTransfer(data)
  }

  async approveTransfer(leaseId: string, transferId: string): Promise<LeaseTransfer> {
    const response = await this.client.post(`/leases/${leaseId}/transfers/${transferId}/approve`)
    const data = response.data?.data?.transfer || response.data?.data
    return this.transformTransfer(data)
  }

  async rejectTransfer(
    leaseId: string,
    transferId: string,
    req: RejectTransferRequest,
  ): Promise<LeaseTransfer> {
    const response = await this.client.post(`/leases/${leaseId}/transfers/${transferId}/reject`, {
      reason: req.reason,
    })
    const data = response.data?.data?.transfer || response.data?.data
    return this.transformTransfer(data)
  }

  async cancelTransfer(leaseId: string, transferId: string): Promise<LeaseTransfer> {
    const response = await this.client.post(`/leases/${leaseId}/transfers/${transferId}/cancel`)
    const data = response.data?.data?.transfer || response.data?.data
    return this.transformTransfer(data)
  }

  // ─── Auto-Renewal API Methods ───

  async optOutRenewal(leaseId: string, req: OptOutRenewalRequest): Promise<void> {
    await this.client.post(`/leases/${leaseId}/opt-out-renewal`, { reason: req.reason })
  }

  // Mock data methods for demo purposes
  private getMockLeases(filters?: LeaseFilters): LeaseListResponse {
    const mockLeases = this.getAllMockLeases()

    let filtered = mockLeases
    if (filters?.status) {
      const statuses = Array.isArray(filters.status) ? filters.status : [filters.status]
      filtered = filtered.filter((l) => statuses.includes(l.status))
    }
    if (filters?.propertyId) {
      filtered = filtered.filter((l) => l.propertyId === filters.propertyId)
    }
    if (filters?.tenantId) {
      filtered = filtered.filter((l) => l.tenantId === filters.tenantId)
    }

    const page = filters?.page || 1
    const limit = filters?.limit || 10
    const start = (page - 1) * limit
    const paginated = filtered.slice(start, start + limit)

    return {
      leases: paginated,
      total: filtered.length,
      page,
      limit,
      hasMore: start + limit < filtered.length,
    }
  }

  private getMockLease(id: string): Lease {
    const leases = this.getAllMockLeases()
    return leases.find((l) => l.id === id) || leases[0]
  }

  private getMockCreatedLease(data: CreateLeaseRequest): Lease {
    return {
      id: `lease-${Date.now()}`,
      propertyId: data.propertyId,
      propertyName: 'Mock Property',
      propertyAddress: '123 Main St',
      tenantId: data.renterId ?? data.tenantId ?? '',
      tenantName: 'John Doe',
      tenantEmail: 'john@example.com',
      tenantPhone: '+1234567890',
      startDate: data.startDate,
      endDate: data.endDate,
      rentAmount: data.rentAmount,
      securityDeposit: data.securityDeposit,
      paymentDay: data.paymentDay,
      status: 'pending_approval',
      type: data.type,
      terms: data.terms,
      documents: [],
      payments: [],
      renewalOptions: data.renewalOptions,
      specialClauses: data.specialClauses,
      notes: data.notes,
      createdBy: 'current-user',
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString(),
    }
  }

  private getMockDocuments(leaseId: string): LeaseDocument[] {
    return [
      {
        id: 'doc-1',
        name: 'Lease Agreement.pdf',
        type: 'lease_agreement',
        url: '/mock-documents/lease.pdf',
        uploadedAt: '2024-01-01T00:00:00Z',
        uploadedBy: 'user-1',
        size: 1024000,
        mimeType: 'application/pdf',
      },
    ]
  }

  private getMockPayments(leaseId: string): LeasePayment[] {
    return [
      {
        id: 'payment-1',
        leaseId,
        amount: 2000,
        dueDate: '2024-02-01T00:00:00Z',
        paidDate: '2024-01-31T00:00:00Z',
        paymentMethod: 'bank_transfer',
        status: 'paid',
        type: 'rent',
        transactionId: 'TXN123456',
      },
    ]
  }

  private getMockStatistics(): LeaseStatistics {
    return {
      total: 45,
      active: 38,
      draft: 3,
      pending: 2,
      expiringSoon: 5,
      expired: 2,
      terminated: 0,
      totalMonthlyRent: 76000,
      averageRentAmount: 2000,
      occupancyRate: 84.4,
      renewalRate: 75,
      averageLeaseDuration: 12,
    }
  }

  private getMockExpiringLeases(daysAhead: number): Lease[] {
    const leases = this.getAllMockLeases()
    const futureDate = new Date()
    futureDate.setDate(futureDate.getDate() + daysAhead)

    return leases.filter((l) => {
      const endDate = new Date(l.endDate)
      return endDate <= futureDate && l.status === 'active'
    })
  }

  private getAllMockLeases(): Lease[] {
    const now = new Date()
    const oneMonthAgo = new Date(now.getFullYear(), now.getMonth() - 1, now.getDate())
    const oneMonthFromNow = new Date(now.getFullYear(), now.getMonth() + 1, now.getDate())
    const oneYearFromNow = new Date(now.getFullYear() + 1, now.getMonth(), now.getDate())

    return [
      {
        id: 'lease-1',
        propertyId: 'prop-1',
        propertyName: 'Modern Downtown Apartment',
        propertyAddress: '123 Main Street, New York, NY 10001',
        tenantId: 'tenant-1',
        tenantName: 'John Smith',
        tenantEmail: 'john.smith@example.com',
        tenantPhone: '+1 (555) 123-4567',
        startDate: oneMonthAgo.toISOString(),
        endDate: oneYearFromNow.toISOString(),
        rentAmount: 2500,
        securityDeposit: 5000,
        paymentDay: 1,
        status: 'active',
        type: 'fixed_term',
        terms: {
          duration: 12,
          autoRenewal: false,
          noticePeriod: 30,
          rentIncreaseRate: 3,
          rentIncreaseFrequency: 'annual',
          lateFeeAmount: 50,
          lateFeeGracePeriod: 5,
          utilities: {
            included: ['water', 'trash'],
            tenantResponsible: ['electricity', 'gas', 'internet'],
          },
          maintenance: {
            landlordResponsible: ['hvac', 'plumbing', 'structural'],
            tenantResponsible: ['cleaning', 'minor repairs'],
          },
          pets: {
            allowed: true,
            deposit: 500,
            monthlyFee: 25,
            restrictions: ['No dogs over 50 lbs'],
          },
          subletting: {
            allowed: false,
            requiresApproval: true,
          },
          parkingSpaces: 1,
          storageUnit: false,
        },
        documents: [],
        payments: [],
        renewalOptions: {
          renewable: true,
          renewalNoticePeriod: 30,
          maxRenewals: 2,
          currentRenewalCount: 0,
        },
        createdBy: 'user-1',
        createdAt: oneMonthAgo.toISOString(),
        updatedAt: oneMonthAgo.toISOString(),
      },
      {
        id: 'lease-2',
        propertyId: 'prop-2',
        propertyName: 'Suburban Family House',
        propertyAddress: '456 Oak Avenue, Los Angeles, CA 90210',
        tenantId: 'tenant-2',
        tenantName: 'Jane Doe',
        tenantEmail: 'jane.doe@example.com',
        tenantPhone: '+1 (555) 987-6543',
        startDate: oneMonthAgo.toISOString(),
        endDate: oneMonthFromNow.toISOString(),
        rentAmount: 3200,
        securityDeposit: 6400,
        paymentDay: 15,
        status: 'expiring_soon',
        type: 'fixed_term',
        terms: {
          duration: 12,
          autoRenewal: true,
          noticePeriod: 60,
          rentIncreaseRate: 2.5,
          rentIncreaseFrequency: 'annual',
          lateFeeAmount: 75,
          lateFeeGracePeriod: 3,
          utilities: {
            included: [],
            tenantResponsible: ['water', 'electricity', 'gas', 'trash', 'internet'],
          },
          maintenance: {
            landlordResponsible: ['roof', 'foundation', 'major appliances'],
            tenantResponsible: ['lawn care', 'cleaning', 'minor repairs'],
          },
          pets: {
            allowed: true,
            deposit: 1000,
            monthlyFee: 50,
          },
          subletting: {
            allowed: true,
            requiresApproval: true,
          },
          parkingSpaces: 2,
          storageUnit: true,
        },
        documents: [],
        payments: [],
        createdBy: 'user-1',
        createdAt: '2023-01-15T00:00:00Z',
        updatedAt: '2024-01-15T00:00:00Z',
      },
    ]
  }

  /**
   * Export leases as a CSV file.
   *
   * Returns a Blob the caller streams to disk via an `<a download>` click.
   * Backed by `GET /api/v1/leases/export` — see the lease export
   * proposal for the full column inventory and the legacy-migration use case
   * (`include_legacy_ids` is permission-gated on `tenant.bulk_import`).
   */
  async exportLeases(opts: ExportLeasesOptions = {}): Promise<Blob> {
    const params: Record<string, string> = {}
    if (opts.activeOnly) params.active_only = 'true'
    if (opts.status) params.status = opts.status
    if (opts.propertyId) params.property_id = opts.propertyId
    // include_renter / include_property default to true server-side; we only
    // pass the flag when the user explicitly opts out.
    if (opts.includeRenter === false) params.include_renter = 'false'
    if (opts.includeProperty === false) params.include_property = 'false'
    if (opts.includeOwner) params.include_owner = 'true'
    if (opts.includeLegacyIds) params.include_legacy_ids = 'true'

    const queryParams = buildQueryParams(params)
    const url = queryParams ? `/leases/export?${queryParams}` : '/leases/export'
    const response = await this.client.get(url, { responseType: 'blob' })
    return response.data as Blob
  }
}

/** Options accepted by {@link LeaseApiService.exportLeases}. */
export interface ExportLeasesOptions {
  /** Filter to status='active'. Mutually exclusive with `status` (server-side: `status` wins). */
  activeOnly?: boolean
  /** Explicit status filter (overrides activeOnly server-side). */
  status?: string
  /** UUID of a property to scope the export to. */
  propertyId?: string
  /** Server-side default is true; pass false to omit the renter columns. */
  includeRenter?: boolean
  /** Server-side default is true; pass false to omit the property/unit columns. */
  includeProperty?: boolean
  /** Add the owner column family (server-side default false). */
  includeOwner?: boolean
  /**
   * Add the six `legacy_*_id` columns (server-side default false).
   * Permission-gated on `tenant.bulk_import` — caller will receive 403 otherwise.
   */
  includeLegacyIds?: boolean
}

export const leaseApi = new LeaseApiService()

/** Backend error code raised by the activation gate when the initial obligation
 *  (first payment) hasn't been collected yet. */
export const LEASE_FIRST_PAYMENT_NOT_COLLECTED = 'LEASE_FIRST_PAYMENT_NOT_COLLECTED'

/** True when an activateLease() rejection is the first-payment gate (HTTP 409). */
export function isFirstPaymentRequiredError(err: any): boolean {
  const code = err?.response?.data?.error?.code || err?.response?.data?.code
  return code === LEASE_FIRST_PAYMENT_NOT_COLLECTED
}

// Legacy compatibility - keep static interface for backward compatibility
export const LeaseService = {
  getLeases: (filters?: LeaseFilters) => leaseApi.getLeases(filters),
  getLease: (id: string) => leaseApi.getLease(id),
  createLease: (leaseData: CreateLeaseRequest) => leaseApi.createLease(leaseData),
  updateLease: (id: string, updates: UpdateLeaseRequest) => leaseApi.updateLease(id, updates),
  deleteLease: (id: string) => leaseApi.deleteLease(id),
  signLease: (leaseId: string, signedContractUrl: string) =>
    leaseApi.signLease(leaseId, signedContractUrl),
  activateLease: (leaseId: string) => leaseApi.activateLease(leaseId),
  renewLease: (renewalData: LeaseRenewalRequest) => leaseApi.renewLease(renewalData),
  terminateLease: (terminationData: LeaseTerminationRequest) =>
    leaseApi.terminateLease(terminationData),
  adjustRent: (adjustmentData: RentAdjustmentRequest) => leaseApi.adjustRent(adjustmentData),
  uploadLeaseDocuments: (leaseId: string, files: File[], onProgress?: any) =>
    leaseApi.uploadLeaseDocuments(leaseId, files, onProgress),
  getLeasePayments: (leaseId: string) => leaseApi.getLeasePayments(leaseId),
  getLeaseStatistics: () => leaseApi.getLeaseStatistics(),
  getExpiringLeases: (daysAhead?: number) => leaseApi.getExpiringLeases(daysAhead),
  sendRenewalReminder: (leaseId: string) => leaseApi.sendRenewalReminder(leaseId),
  generateLeaseAgreement: (leaseId: string) => leaseApi.generateLeaseAgreement(leaseId),
}
