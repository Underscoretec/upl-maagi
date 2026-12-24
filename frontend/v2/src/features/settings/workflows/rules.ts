import type { ApiEffectiveWorkflow, ApiStage } from './api'

/**
 * Which steps an agency may switch. The API only knows "required", so this list
 * is the old app's (ConfigWorkflowsPanel.vue), kept until the API says it.
 */
const CONFIGURABLE_STEPS: Record<string, readonly string[]> = {
  prospect_to_renter: ['visiting', 'in_vetting', 'pre_delivery', 'delivering', 'keys_handed_over'],
  lease_lifecycle: ['pending'],
  renter_account_settlement: ['in_collections'],
  owner_account_payout: [],
}

/** Optional for the backend, but always part of the process (also from the old app). */
const FORCED_MILESTONES: Record<string, readonly string[]> = {
  prospect_to_renter: ['lease_created', 'payment_received'],
}

/** Not released in v2. */
export const HIDDEN_WORKFLOWS: readonly string[] = ['maintenance_request']

/** milestone: always there; optional: the agency chooses; state: a status MAAGI manages. */
export type StageKind = 'milestone' | 'optional' | 'state'

export function stageKind(type: string, stage: ApiStage): StageKind {
  if (stage.required || FORCED_MILESTONES[type]?.includes(stage.id)) return 'milestone'
  return CONFIGURABLE_STEPS[type]?.includes(stage.id) ? 'optional' : 'state'
}

/** The other places a record can end up, beyond the ordered steps. */
export function exceptionStates(effective: ApiEffectiveWorkflow, stages: ApiStage[]): string[] {
  const known = new Set(stages.map((stage) => stage.id))
  const all = [
    effective.universal_transitions,
    effective.terminal_states,
    effective.reopenable_states,
    effective.suspendable_states,
  ].flatMap((ids) => ids ?? [])
  return [...new Set(all)].filter((id) => !known.has(id))
}

/** Each stage's documents: as they apply now, or as defined for a stage that is off. */
export function stageDocuments(effective: ApiEffectiveWorkflow, stages: ApiStage[]) {
  const of = (list: ApiStage[] | null, id: string) =>
    list?.find((stage) => stage.id === id)?.document_outputs
  return stages.flatMap((stage) => {
    const outputs =
      of(effective.active_stages, stage.id) ?? of(effective.all_stages, stage.id) ?? []
    return outputs.length ? [{ stage, outputs }] : []
  })
}
