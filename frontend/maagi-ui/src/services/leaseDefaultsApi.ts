import { apiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'

// ─── Public TS shape (camelCase) ─────────────────────────────────────────────

export type BillingBasis = 'advance' | 'arrears'
export type PaymentFrequency =
  | 'monthly' | 'bimonthly' | 'quarterly' | 'quadrimonthly' | 'semi_annually' | 'annually'
export type DueDayOverflow = 'clamp' | 'next_month'
// Mirrors the backend CalcKind values. Kept as received: collapsing them (e.g. percent_of_base → fixed)
// misreads the catalog and, through replaceFeeCatalog, would rewrite the tenant's fees with the wrong kind.
export type FeeKind =
  | 'fixed'
  | 'percent_of_monthly_rent'
  | 'percent_of_base'
  | 'fixed_per_unit'
  | 'fixed_per_prepaid_month'
  | 'operator_input'

export interface FirstPaymentConfig {
  depositMonths?: number
  prepaidRentMonths?: number | null
  feeCodes?: string[]
}

export interface PaymentProfile {
  basis?: BillingBasis | ''
  frequency?: PaymentFrequency | ''
  dueDay?: number
  dueDayOverflow?: DueDayOverflow | ''
  graceDays?: number
  firstPayment?: FirstPaymentConfig
}

export interface CatalogFee {
  code: string
  translations: Record<string, string>
  defaultAmount: string
  currency: string
  defaultKind: FeeKind
}

export interface LeaseDefaults {
  paymentProfile?: PaymentProfile | null
  feeCatalog?: CatalogFee[]
}

// ─── Effective (resolved L0→L1→L2) view with provenance ──────────────────────
// Powers the inherited-vs-override card: each field carries an origin so the UI
// can badge it "inherited" (country/platform default) or "custom" (this agency).

export type FieldOrigin = 'inherited' | 'custom'

export interface EffectiveSection {
  /** Resolved effective values, keyed by snake_case field name. */
  effective: Record<string, unknown>
  /** Per-field origin: "inherited" (L0/L1) or "custom" (L2 tenant override). */
  fieldOrigins: Record<string, FieldOrigin>
}

export interface EffectiveFee extends CatalogFee {
  origin: FieldOrigin
}

export interface FinancialEffective {
  paymentProfile: EffectiveSection
  firstPayment: EffectiveSection
  feeCatalog: EffectiveFee[]
}

export class LeaseDefaultsApiError extends Error {
  readonly code: string
  readonly status: number
  constructor(code: string, message: string, status: number) {
    super(message)
    this.code = code
    this.status = status
  }
}

// ─── Wire types (snake_case) ─────────────────────────────────────────────────

interface TenantCurrentResponse {
  settings?: { lease_defaults?: LeaseDefaultsWire }
}

interface LeaseDefaultsWire {
  payment_profile?: PaymentProfileWire | null
  fee_catalog?: CatalogFeeWire[]
}

interface PaymentProfileWire {
  basis?: string
  frequency?: string
  due_day?: number
  due_day_overflow?: string
  grace_days?: number
  first_payment?: {
    deposit_months?: number
    prepaid_rent_months?: number | null
    fee_codes?: string[]
  }
}

interface CatalogFeeWire {
  code: string
  translations: Record<string, string>
  default_amount: string
  currency: string
  default_kind: string
}

interface UpdateResponseWire {
  lease_defaults: LeaseDefaultsWire
}

interface EffectiveSectionWire {
  effective?: Record<string, unknown>
  field_origins?: Record<string, string>
}

interface FinancialEffectiveWire {
  payment_profile?: EffectiveSectionWire
  first_payment?: EffectiveSectionWire
  fee_catalog?: (CatalogFeeWire & { origin?: string })[]
}

interface PaymentProfilePatchWire {
  basis?: string
  frequency?: string
  due_day?: number
  due_day_overflow?: string
  grace_days?: number
  first_payment?: {
    deposit_months?: number
    prepaid_rent_months?: number
    fee_codes?: string[]
  }
}

// ─── Mapping ─────────────────────────────────────────────────────────────────

function profileFromWire(w?: PaymentProfileWire | null): PaymentProfile | undefined {
  if (!w) return undefined
  return {
    basis: (w.basis as BillingBasis) || '',
    frequency: (w.frequency as PaymentFrequency) || '',
    dueDay: w.due_day,
    dueDayOverflow: (w.due_day_overflow as DueDayOverflow) || '',
    graceDays: w.grace_days,
    firstPayment: w.first_payment
      ? {
          depositMonths: w.first_payment.deposit_months,
          prepaidRentMonths: w.first_payment.prepaid_rent_months ?? null,
          feeCodes: w.first_payment.fee_codes ?? [],
        }
      : undefined,
  }
}

function feeFromWire(w: CatalogFeeWire): CatalogFee {
  return {
    code: w.code,
    translations: w.translations,
    defaultAmount: w.default_amount,
    currency: w.currency,
    defaultKind: (w.default_kind || 'fixed') as FeeKind,
  }
}

function feeToWire(f: CatalogFee): CatalogFeeWire {
  return {
    code: f.code,
    translations: f.translations,
    default_amount: f.defaultAmount,
    currency: f.currency,
    default_kind: f.defaultKind,
  }
}

function sectionFromWire(w?: EffectiveSectionWire): EffectiveSection {
  const origins = Object.entries(w?.field_origins ?? {}).map(
    ([k, v]) => [k, v === 'custom' ? 'custom' : 'inherited'] as [string, FieldOrigin]
  )
  return {
    effective: w?.effective ?? {},
    fieldOrigins: Object.fromEntries(origins) as Record<string, FieldOrigin>,
  }
}

function defaultsFromWire(w?: LeaseDefaultsWire): LeaseDefaults {
  if (!w) return { paymentProfile: undefined, feeCatalog: [] }
  return {
    paymentProfile: profileFromWire(w.payment_profile),
    feeCatalog: (w.fee_catalog ?? []).map(feeFromWire),
  }
}

function profilePatchToWire(p: PaymentProfile): PaymentProfilePatchWire {
  const out: PaymentProfilePatchWire = {}
  if (p.basis) out.basis = p.basis
  if (p.frequency) out.frequency = p.frequency
  if (typeof p.dueDay === 'number') out.due_day = p.dueDay
  if (p.dueDayOverflow) out.due_day_overflow = p.dueDayOverflow
  if (typeof p.graceDays === 'number') out.grace_days = p.graceDays
  if (p.firstPayment) {
    const fp: PaymentProfilePatchWire['first_payment'] = {}
    if (typeof p.firstPayment.depositMonths === 'number') fp.deposit_months = p.firstPayment.depositMonths
    if (typeof p.firstPayment.prepaidRentMonths === 'number') fp.prepaid_rent_months = p.firstPayment.prepaidRentMonths
    if (p.firstPayment.feeCodes) fp.fee_codes = p.firstPayment.feeCodes
    if (Object.keys(fp).length > 0) out.first_payment = fp
  }
  return out
}

function extractError(err: unknown, fallbackCode: string): LeaseDefaultsApiError {
  const e = err as {
    response?: { status?: number; data?: { code?: string; message?: string } }
    message?: string
  }
  const status = e?.response?.status ?? 0
  const body = e?.response?.data ?? {}
  return new LeaseDefaultsApiError(
    body?.code ?? fallbackCode,
    body?.message ?? e?.message ?? 'Unknown error',
    status
  )
}

// ─── Service ─────────────────────────────────────────────────────────────────

class LeaseDefaultsApiService {
  /**
   * Reads lease_defaults out of GET /tenants/current. Returns an empty
   * { paymentProfile: undefined, feeCatalog: [] } when the tenant has no
   * lease_defaults section yet (= "use platform defaults everywhere").
   */
  async get(): Promise<LeaseDefaults> {
    try {
      const resp = await apiClient.get<ApiResponse<TenantCurrentResponse>>('/tenants/current')
      const tenant = handleApiResponse(resp)
      return defaultsFromWire(tenant?.settings?.lease_defaults)
    } catch (err) {
      throw extractError(err, 'LEASE_DEFAULTS_LOAD_FAILED')
    }
  }

  /**
   * Reads the resolved Financial customizations (effective fee catalog +
   * payment profile + first-payment composition) with per-field provenance
   * from GET /settings/financial/effective. Used by the lease-defaults
   * card to show which values are inherited from the country pack vs overridden
   * by this agency. Falls back to empty sections when the tenant has no country
   * pack in scope.
   */
  async getFinancialEffective(): Promise<FinancialEffective> {
    try {
      const resp = await apiClient.get<ApiResponse<FinancialEffectiveWire>>(
        '/settings/financial/effective'
      )
      const data = handleApiResponse(resp)
      return {
        paymentProfile: sectionFromWire(data?.payment_profile),
        firstPayment: sectionFromWire(data?.first_payment),
        feeCatalog: (data?.fee_catalog ?? []).map(w => ({
          ...feeFromWire(w),
          origin: (w.origin === 'custom' ? 'custom' : 'inherited') as FieldOrigin,
        })),
      }
    } catch (err) {
      throw extractError(err, 'LEASE_DEFAULTS_EFFECTIVE_FAILED')
    }
  }

  async updatePaymentProfile(profile: PaymentProfile, reason: string): Promise<LeaseDefaults> {
    try {
      const resp = await apiClient.patch<ApiResponse<UpdateResponseWire>>(
        '/settings/lease-defaults',
        { payment_profile: profilePatchToWire(profile), reason }
      )
      const data = handleApiResponse(resp)
      return defaultsFromWire(data.lease_defaults)
    } catch (err) {
      throw extractError(err, 'LEASE_DEFAULTS_UPDATE_FAILED')
    }
  }

  /**
   * Removes the tenant-level (L2) override for the given field paths so resolution falls back to the
   * country pack / platform default — i.e. "reset to recommended default". Paths use the closed
   * vocabulary of PATCH /settings/lease-defaults `clear`, e.g.
   * `payment_profile.first_payment.deposit_months`.
   */
  async clearPaymentProfileFields(paths: string[], reason: string): Promise<LeaseDefaults> {
    try {
      const resp = await apiClient.patch<ApiResponse<UpdateResponseWire>>(
        '/settings/lease-defaults',
        { clear: paths, reason }
      )
      const data = handleApiResponse(resp)
      return defaultsFromWire(data.lease_defaults)
    } catch (err) {
      throw extractError(err, 'LEASE_DEFAULTS_CLEAR_FAILED')
    }
  }

  async replaceFeeCatalog(fees: CatalogFee[], reason: string): Promise<LeaseDefaults> {
    try {
      const resp = await apiClient.put<ApiResponse<UpdateResponseWire>>(
        '/settings/fee-catalog',
        { fees: fees.map(feeToWire), reason }
      )
      const data = handleApiResponse(resp)
      return defaultsFromWire(data.lease_defaults)
    } catch (err) {
      throw extractError(err, 'LEASE_DEFAULTS_FEE_CATALOG_FAILED')
    }
  }

  /**
   * Phase 3.2 — set the per-lease cadence + first-payment override on an
   * existing lease. PATCHes the lease's partial-update endpoint with a
   * settings.payment_profile sparse payload. Sending an empty profile
   * clears all overrides (lease falls back to tenant defaults at the next
   * resolver pass). Does NOT regenerate the recurring schedule in v1.
   *
   * Uses PATCH /leases/:id — the legacy PUT was removed (410 Gone).
   */
  async updateLeasePaymentProfile(leaseId: string, profile: PaymentProfile): Promise<void> {
    try {
      await apiClient.patch(`/leases/${leaseId}`, {
        settings: {
          payment_profile: profilePatchToWire(profile),
        },
      })
    } catch (err) {
      throw extractError(err, 'LEASE_SETTINGS_UPDATE_FAILED')
    }
  }
}

export const leaseDefaultsApi = new LeaseDefaultsApiService()
