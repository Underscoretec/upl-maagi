/**
 * Owner recovery plans (GET/POST /owner-recovery-plans, GET/PATCH /owner-recovery-plans/{id}).
 *
 * An owner who owes the agency repays over several disbursements, on instalments set in an
 * agreement; the agency owner approves the plan. The API speaks minor units; amounts are converted
 * here so components work in display units.
 */
import { apiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'
import { fromMinorUnits, toMinorUnits } from '@/utils/currency'

export type RecoveryPlanStatus = 'requested' | 'approved' | 'completed' | 'rejected' | 'cancelled'
export type RecoveryPlanAction = 'approve' | 'reject' | 'cancel'

export interface RecoveryPlanInstalment {
  seq: number
  dueOn: string // YYYY-MM-DD
  amount: number
  due: boolean
}

export interface RecoveryPlan {
  id: string
  ownerId: string
  ownerName: string
  /** The owner's title code; none for a company. */
  ownerSalutation?: string
  currency: string
  total: number
  debt: number
  agreementRef: string
  notes: string
  status: RecoveryPlanStatus
  createdAt: string
  createdByName: string
  decidedAt: string | null
  decidedByName: string
  decisionReason: string
  cancelledAt: string | null
  dueSoFar: number
  remaining: number
  instalmentsDue: number
  instalmentsTotal: number
  nextDueOn: string | null
  instalments: RecoveryPlanInstalment[]
}

export interface NewRecoveryPlan {
  ownerId: string
  currency: string
  agreementRef: string
  notes: string
  instalments: { dueOn: string; amount: number }[]
}

type Raw = Record<string, unknown>
const str = (v: unknown): string => (typeof v === 'string' ? v : '')
const int = (v: unknown): number => (typeof v === 'number' ? v : 0)
const strOrNull = (v: unknown): string | null => (typeof v === 'string' && v !== '' ? v : null)
const day = (v: unknown): string => str(v).slice(0, 10)

function toPlan(raw: Raw): RecoveryPlan {
  const currency = str(raw.currency) || 'XOF'
  const money = (v: unknown) => fromMinorUnits(int(v), currency)
  return {
    id: str(raw.id),
    ownerId: str(raw.owner_id),
    ownerName: str(raw.owner_name),
    ownerSalutation: str(raw.owner_salutation) || undefined,
    currency,
    total: money(raw.total),
    debt: money(raw.debt),
    agreementRef: str(raw.agreement_ref),
    notes: str(raw.notes),
    status: (str(raw.status) || 'requested') as RecoveryPlanStatus,
    createdAt: str(raw.created_at),
    createdByName: str(raw.created_by_name),
    decidedAt: strOrNull(raw.decided_at),
    decidedByName: str(raw.decided_by_name),
    decisionReason: str(raw.decision_reason),
    cancelledAt: strOrNull(raw.cancelled_at),
    dueSoFar: money(raw.due_so_far),
    remaining: money(raw.remaining),
    instalmentsDue: int(raw.instalments_due),
    instalmentsTotal: int(raw.instalments_total),
    nextDueOn: raw.next_due_on ? day(raw.next_due_on) : null,
    instalments: ((raw.instalments as Raw[] | null) ?? []).map(i => ({
      seq: int(i.seq), dueOn: day(i.due_on), amount: money(i.amount), due: i.due === true,
    })),
  }
}

export const recoveryPlansApi = {
  async list(ownerId?: string): Promise<RecoveryPlan[]> {
    const response = await apiClient.get<ApiResponse<Raw[]>>('/owner-recovery-plans', { params: ownerId ? { owner_id: ownerId } : {} })
    return (handleApiResponse(response) ?? []).map(toPlan)
  },

  async get(id: string): Promise<RecoveryPlan> {
    const response = await apiClient.get<ApiResponse<Raw>>(`/owner-recovery-plans/${encodeURIComponent(id)}`)
    return toPlan(handleApiResponse(response) ?? {})
  },

  /** Proposes a plan; it waits for the agency owner. */
  async create(plan: NewRecoveryPlan): Promise<RecoveryPlan> {
    const response = await apiClient.post<ApiResponse<Raw>>('/owner-recovery-plans', {
      owner_id: plan.ownerId,
      agreement_ref: plan.agreementRef,
      notes: plan.notes,
      instalments: plan.instalments.map(i => ({ due_on: i.dueOn, amount: toMinorUnits(i.amount, plan.currency) })),
    })
    return toPlan(handleApiResponse(response) ?? {})
  },

  async act(id: string, action: RecoveryPlanAction, reason = ''): Promise<RecoveryPlan> {
    const response = await apiClient.patch<ApiResponse<Raw>>(`/owner-recovery-plans/${encodeURIComponent(id)}`, { action, reason })
    return toPlan(handleApiResponse(response) ?? {})
  },
}

/** The error code of a failed request (recovery_plan_*), for a translated message. */
export function recoveryPlanErrorCode(err: unknown): string {
  const data = (err as { response?: { data?: Raw } })?.response?.data
  const code = str(data?.code) || str((data?.error as Raw | undefined)?.code)
  return code
}

export default recoveryPlansApi
