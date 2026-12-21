import { apiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'

// ─── Public types (camelCase) ────────────────────────────────────────────────

export type CommissionScope = 'tenant' | 'engagement' | 'property' | 'unit' | 'lease'
export type CommissionKind = 'management' | 'renewal'
export type CommissionCalcType = 'percentage' | 'fixed'

export interface Money {
  amount: number // minor units
  currency: string
}

export interface CommissionRule {
  id: string
  scope: CommissionScope
  scopeId?: string
  kind: CommissionKind
  calcType: CommissionCalcType
  ratePercent?: number // present for percentage rules
  amount?: Money // present for fixed rules
  /** Present for tiered rules (calcType is then 'tiered' on the wire); `upTo` is in minor units, null = last open band. */
  tiers?: { upTo: number | null; ratePercent: number }[]
  tierMode?: string
  basis: string
  trigger: string
  effectiveFrom?: string
  effectiveTo?: string
  notes?: string
  createdAt: string
  updatedAt: string
  version: number
}

// CommissionRuleInput is the create/update payload; omit fields to leave them
// unchanged on update.
export interface CommissionRuleInput {
  scope?: CommissionScope
  scopeId?: string | null
  kind?: CommissionKind
  calcType?: CommissionCalcType
  ratePercent?: number
  amount?: Money
  basis?: string
  trigger?: string
  effectiveFrom?: string | null
  effectiveTo?: string | null
  notes?: string
}

export interface EffectiveChain {
  leaseId?: string
  unitId?: string
  propertyId?: string
  engagementId?: string
  kind?: CommissionKind
  asOf?: string
}

export class CommissionRuleApiError extends Error {
  readonly code: string
  readonly status: number
  constructor(code: string, message: string, status: number) {
    super(message)
    this.code = code
    this.status = status
  }
}

// ─── Wire types (snake_case) ─────────────────────────────────────────────────

interface MoneyWire {
  amount: number
  currency: string
}

interface CommissionRuleWire {
  id: string
  scope: CommissionScope
  scope_id?: string
  kind: CommissionKind
  calc_type: CommissionCalcType
  rate_percent?: number
  amount?: MoneyWire
  tiers?: { up_to: number | null; rate_percent: number }[]
  tier_mode?: string
  basis: string
  trigger: string
  effective_from?: string
  effective_to?: string
  notes?: string
  created_at: string
  updated_at: string
  version: number
}

interface CommissionRuleRequestWire {
  scope?: CommissionScope
  scope_id?: string | null
  kind?: CommissionKind
  calc_type?: CommissionCalcType
  rate_percent?: number
  amount?: MoneyWire
  basis?: string
  trigger?: string
  effective_from?: string | null
  effective_to?: string | null
  notes?: string
}

function fromWire(w: CommissionRuleWire): CommissionRule {
  return {
    id: w.id,
    scope: w.scope,
    scopeId: w.scope_id,
    kind: w.kind,
    calcType: w.calc_type,
    ratePercent: w.rate_percent,
    amount: w.amount ? { amount: w.amount.amount, currency: w.amount.currency } : undefined,
    tiers: w.tiers?.map(t => ({ upTo: t.up_to ?? null, ratePercent: t.rate_percent })),
    tierMode: w.tier_mode || undefined,
    basis: w.basis,
    trigger: w.trigger,
    effectiveFrom: w.effective_from,
    effectiveTo: w.effective_to,
    notes: w.notes,
    createdAt: w.created_at,
    updatedAt: w.updated_at,
    version: w.version,
  }
}

function toWire(input: CommissionRuleInput): CommissionRuleRequestWire {
  const out: CommissionRuleRequestWire = {}
  if (input.scope !== undefined) out.scope = input.scope
  if (input.scopeId !== undefined) out.scope_id = input.scopeId
  if (input.kind !== undefined) out.kind = input.kind
  if (input.calcType !== undefined) out.calc_type = input.calcType
  if (input.ratePercent !== undefined) out.rate_percent = input.ratePercent
  if (input.amount !== undefined)
    out.amount = { amount: input.amount.amount, currency: input.amount.currency }
  if (input.basis !== undefined) out.basis = input.basis
  if (input.trigger !== undefined) out.trigger = input.trigger
  if (input.effectiveFrom !== undefined) out.effective_from = input.effectiveFrom
  if (input.effectiveTo !== undefined) out.effective_to = input.effectiveTo
  if (input.notes !== undefined) out.notes = input.notes
  return out
}

function extractError(err: unknown, fallbackCode: string): CommissionRuleApiError {
  const e = err as {
    response?: { status?: number; data?: { code?: string; message?: string } }
    message?: string
  }
  const status = e?.response?.status ?? 0
  const body = e?.response?.data ?? {}
  return new CommissionRuleApiError(
    body?.code ?? fallbackCode,
    body?.message ?? e?.message ?? 'Unknown error',
    status,
  )
}

// ─── Service ─────────────────────────────────────────────────────────────────

class CommissionRuleApiService {
  /** Lists the tenant's commission rules, optionally filtered. */
  async list(params?: {
    scope?: CommissionScope
    scopeId?: string
    kind?: CommissionKind
    includeExpired?: boolean
  }): Promise<CommissionRule[]> {
    try {
      const resp = await apiClient.get<ApiResponse<CommissionRuleWire[]>>('/commission-rules', {
        params: {
          scope: params?.scope,
          scope_id: params?.scopeId,
          kind: params?.kind,
          include_expired: params?.includeExpired ? 'true' : undefined,
        },
      })
      const data = handleApiResponse(resp) ?? []
      return data.map(fromWire)
    } catch (err) {
      throw extractError(err, 'COMMISSION_RULES_LOAD_FAILED')
    }
  }

  /** Fetches one rule by id. */
  async get(id: string): Promise<CommissionRule> {
    try {
      const resp = await apiClient.get<ApiResponse<CommissionRuleWire>>(`/commission-rules/${id}`)
      return fromWire(handleApiResponse(resp))
    } catch (err) {
      throw extractError(err, 'COMMISSION_RULE_LOAD_FAILED')
    }
  }

  /** Creates an override. */
  async create(input: CommissionRuleInput): Promise<CommissionRule> {
    try {
      const resp = await apiClient.post<ApiResponse<CommissionRuleWire>>(
        '/commission-rules',
        toWire(input),
      )
      return fromWire(handleApiResponse(resp))
    } catch (err) {
      throw extractError(err, 'COMMISSION_RULE_CREATE_FAILED')
    }
  }

  /** Updates the mutable fields of a rule (scope/kind immutable). */
  async update(id: string, input: CommissionRuleInput): Promise<CommissionRule> {
    try {
      const resp = await apiClient.patch<ApiResponse<CommissionRuleWire>>(
        `/commission-rules/${id}`,
        toWire(input),
      )
      return fromWire(handleApiResponse(resp))
    } catch (err) {
      throw extractError(err, 'COMMISSION_RULE_UPDATE_FAILED')
    }
  }

  /** Deletes a rule. */
  async remove(id: string): Promise<void> {
    try {
      const resp = await apiClient.delete<ApiResponse<{ id: string }>>(`/commission-rules/${id}`)
      handleApiResponse(resp)
    } catch (err) {
      throw extractError(err, 'COMMISSION_RULE_DELETE_FAILED')
    }
  }

  /** Previews the single rule the posting path would resolve for a chain; null = none authored. */
  async effective(chain: EffectiveChain): Promise<CommissionRule | null> {
    try {
      const resp = await apiClient.get<ApiResponse<CommissionRuleWire | null>>(
        '/commission-rules/effective',
        {
          params: {
            lease_id: chain.leaseId,
            unit_id: chain.unitId,
            property_id: chain.propertyId,
            engagement_id: chain.engagementId,
            kind: chain.kind,
            as_of: chain.asOf,
          },
        },
      )
      const data = handleApiResponse(resp)
      return data ? fromWire(data) : null
    } catch (err) {
      throw extractError(err, 'COMMISSION_RULE_EFFECTIVE_FAILED')
    }
  }
}

export const commissionRuleApi = new CommissionRuleApiService()
