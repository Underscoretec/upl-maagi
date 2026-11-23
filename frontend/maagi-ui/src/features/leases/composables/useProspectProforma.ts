/**
 * State machine of a prospect's proforma inside the create-lease form: loads the version
 * history, derives the stage / lock / footer actions / stepper states, and runs the lifecycle
 * calls (save terms, issue, accept, revise, extend). Backend errors are kept raw in `error`
 * so the view can localize them by code.
 */
import { computed, ref, toValue, type MaybeRefOrGetter } from 'vue'
import {
  proformaApi,
  type Proforma,
  type ProformaPatch,
  type ProformaApprovalEvaluation,
  type ProformaApproval,
  type ProformaState,
} from '@/services/proformaApi'
import type { CreateLeaseRequest } from '@/types/lease'
import { toRFC3339 } from '@/utils/date'
import type { StepState } from '../components/createForm/CreateLeaseStepper.vue'

export type ProformaStage = 'draft' | 'issued' | 'pending' | 'agreed'
export type FooterActionId =
  | 'saveDraft'
  | 'send'
  | 'revise'
  | 'withdrawRevise'
  | 'accept'
  | 'sendForApproval'
  | 'awaiting'
  | 'create'

function asEvaluation(a: ProformaApproval | undefined | null): ProformaApprovalEvaluation | null {
  return a ? { required: a.required, diff: a.diff ?? null } : null
}

export function stageOf(p: Proforma | null | undefined): ProformaStage {
  switch (p?.status) {
    case 'issued':
      return 'issued'
    case 'pending_approval':
      return 'pending'
    case 'agreed':
      return 'agreed'
    default:
      // draft, no version yet, or a closed one (superseded / expired / withdrawn): fresh draft.
      return 'draft'
  }
}

export function useProspectProforma(
  prospectId: MaybeRefOrGetter<string | undefined>,
  approvalNeeded: MaybeRefOrGetter<boolean>,
) {
  const history = ref<Proforma[]>([])
  const leaseId = ref<string | null>(null)
  const current = ref<Proforma | null>(null)
  const loaded = ref(false)
  /** Agency validity in days (leasing.proforma_validity_days); 15 until loaded. */
  const validityDays = ref(15)
  const busy = ref(false)
  const error = ref<unknown>(null)
  const justification = ref('')
  const justificationError = ref(false)
  /** Server approval evaluation of the saved draft lease (GET /prospects/:id/proforma `approval`). */
  const approval = ref<ProformaApprovalEvaluation | null>(null)

  const stage = computed(() => stageOf(current.value))
  const locked = computed(() => stage.value !== 'draft')
  const hasProforma = computed(() => history.value.length > 0)
  /** A draft version exists (editable, already persisted). */
  const hasDraftVersion = computed(() => current.value?.status === 'draft')
  const version = computed(() => {
    const c = current.value
    if (!c) return 1
    return c.status === 'draft' || locked.value ? c.version : c.version + 1
  })
  const docNumber = computed(() => {
    const id = toValue(prospectId)
    return id ? `PROF-${id.slice(0, 8).toUpperCase()} · v${version.value}` : null
  })
  const validUntil = computed(() => (locked.value ? (current.value?.valid_until ?? null) : null))
  const extendedFrom = computed(() => (stage.value === 'issued' ? (current.value?.extended_from ?? null) : null))
  const extendReason = computed(() => (stage.value === 'issued' ? (current.value?.extend_reason ?? '') : ''))
  const snapshot = computed(() => (locked.value ? (current.value?.snapshot ?? null) : null))
  /** The version before the current draft, when it was sent back (carries the rejection note). */
  const returnedNote = computed(() => {
    if (stage.value !== 'draft' || !hasDraftVersion.value) return null
    const prev = history.value[1]
    return prev && prev.status === 'superseded' && prev.note ? { version: prev.version, note: prev.note } : null
  })

  /** The current version ended without agreement (expired / withdrawn): its unit was released. */
  const closedNote = computed(() => {
    const c = current.value
    if (!c || (c.status !== 'expired' && c.status !== 'withdrawn')) return null
    return { version: c.version, status: c.status, at: c.status === 'expired' ? (c.valid_until ?? null) : (c.updated_at ?? null) }
  })

  const versions = computed(() =>
    history.value.map((p) => ({
      id: p.id,
      version: p.version,
      status: p.status,
      totalMinor: p.total_minor ?? p.snapshot?.total_minor ?? null,
      note: p.status === 'superseded' ? (p.note ?? '') : '',
      current: p.id === current.value?.id,
    })),
  )

  const actions = computed<{
    primary: { id: FooterActionId; disabled: boolean }
    secondary: { id: FooterActionId }
  }>(() => {
    switch (stage.value) {
      case 'issued':
        return {
          primary: { id: toValue(approvalNeeded) ? 'sendForApproval' : 'accept', disabled: false },
          secondary: { id: 'revise' },
        }
      case 'pending':
        return { primary: { id: 'awaiting', disabled: true }, secondary: { id: 'withdrawRevise' } }
      case 'agreed':
        return { primary: { id: 'create', disabled: false }, secondary: { id: 'withdrawRevise' } }
      default:
        return { primary: { id: 'send', disabled: false }, secondary: { id: 'saveDraft' } }
    }
  })

  /** Stepper states for the Financials / Approval / Contract steps. */
  const stepStates = computed<Record<'proforma' | 'approval' | 'contract', StepState>>(() => {
    switch (stage.value) {
      case 'issued':
      case 'pending':
        return { proforma: 'done', approval: 'active', contract: 'upcoming' }
      case 'agreed':
        return { proforma: 'done', approval: 'done', contract: 'active' }
      default:
        return { proforma: 'active', approval: 'upcoming', contract: 'upcoming' }
    }
  })

  function apply(state: ProformaState) {
    const list = state.history ?? []
    history.value = list
    current.value = state.current ?? list[0] ?? null
    leaseId.value = state.lease_id ?? current.value?.lease_id ?? null
    if (typeof state.validity_days === 'number' && state.validity_days > 0) validityDays.value = state.validity_days
    // The top-level evaluation exists for a draft; a locked version keeps its own recorded diff.
    approval.value = state.approval ?? asEvaluation(current.value?.approval) ?? null
  }

  function requireId(): string {
    const id = toValue(prospectId)
    if (!id) throw new Error('prospect id is required')
    return id
  }

  async function run(fn: () => Promise<ProformaState>): Promise<boolean> {
    busy.value = true
    error.value = null
    try {
      apply(await fn())
      return true
    } catch (e) {
      error.value = e
      return false
    } finally {
      busy.value = false
    }
  }

  const patch = (body: ProformaPatch) => run(() => proformaApi.transition(requireId(), body))

  async function load(): Promise<boolean> {
    const ok = await run(() => proformaApi.get(requireId()))
    loaded.value = true
    return ok
  }

  function saveDraft(request: CreateLeaseRequest): Promise<boolean> {
    return run(() => proformaApi.saveLeaseTerms(requireId(), request))
  }

  /** PUT lease-terms (unless an unchanged draft is already saved), then PATCH issue. */
  async function saveAndSend(request: CreateLeaseRequest, dirty: boolean): Promise<boolean> {
    if (dirty || !hasDraftVersion.value) {
      if (!(await saveDraft(request))) return false
    }
    return patch({ action: 'issue' })
  }

  async function accept(): Promise<boolean> {
    const needed = toValue(approvalNeeded)
    const text = justification.value.trim()
    if (needed && !text) {
      justificationError.value = true
      return false
    }
    justificationError.value = false
    return patch({ action: 'accept', justification: needed ? text : undefined })
  }

  async function revise(): Promise<boolean> {
    const ok = await patch({ action: 'revise' })
    if (ok) {
      justification.value = ''
      justificationError.value = false
    }
    return ok
  }

  /** The prospect declined: the version is withdrawn, its draft lease cancelled and the unit released. */
  function withdraw(): Promise<boolean> {
    return patch({ action: 'withdraw' })
  }

  /** `date` is a YYYY-MM-DD calendar day. */
  function extend(date: string, reason: string): Promise<boolean> {
    return patch({
      action: 'extend',
      valid_until: toRFC3339(date) ?? undefined,
      reason: reason.trim() || undefined,
    })
  }

  /**
   * Payload for the create_lease transition: none when a proforma exists (the backend finalizes
   * the agreed draft lease as-is), the form's own request otherwise.
   */
  function leasePayloadForCreate(build: () => CreateLeaseRequest): CreateLeaseRequest | undefined {
    return hasProforma.value ? undefined : build()
  }

  return {
    history,
    leaseId,
    current,
    loaded,
    busy,
    error,
    justification,
    justificationError,
    stage,
    locked,
    hasProforma,
    hasDraftVersion,
    version,
    docNumber,
    validUntil,
    extendedFrom,
    extendReason,
    snapshot,
    returnedNote,
    closedNote,
    validityDays,
    withdraw,
    versions,
    actions,
    stepStates,
    approval,
    load,
    saveDraft,
    saveAndSend,
    accept,
    revise,
    extend,
    leasePayloadForCreate,
  }
}
