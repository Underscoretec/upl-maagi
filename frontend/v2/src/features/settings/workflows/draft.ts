import type { ApiDocumentOutput, ApiEffectiveWorkflow, ApiStage } from './api'
import { stageDocuments } from './rules'

/** What an agency can change in one workflow. */
export interface Draft {
  /** Every step that is not required, on or off. */
  enabled: Record<string, boolean>
  /** Each step's documents. */
  documents: Record<string, ApiDocumentOutput[]>
}

const clean = (output: ApiDocumentOutput): ApiDocumentOutput => ({
  document_type: output.document_type,
  template_id: output.template_id || undefined,
  enabled: output.enabled,
  auto_send: output.enabled && !!output.auto_send,
})

/** The agency's settings as the server has them now. */
export function savedDraft(stages: ApiStage[], effective: ApiEffectiveWorkflow): Draft {
  const active = new Set((effective.active_stages ?? []).map((stage) => stage.id))
  return {
    enabled: Object.fromEntries(
      stages.filter((stage) => !stage.required).map((stage) => [stage.id, active.has(stage.id)]),
    ),
    documents: Object.fromEntries(
      stageDocuments(effective, stages).map(({ stage, outputs }) => [stage.id, outputs.map(clean)]),
    ),
  }
}

export const sameDraft = (a: Draft, b: Draft) => JSON.stringify(a) === JSON.stringify(b)

export function setStep(draft: Draft, id: string, on: boolean): Draft {
  return { ...draft, enabled: { ...draft.enabled, [id]: on } }
}

export function setDocument(
  draft: Draft,
  stage: string,
  type: string,
  change: Partial<ApiDocumentOutput>,
): Draft {
  return {
    ...draft,
    documents: {
      ...draft.documents,
      [stage]: (draft.documents[stage] ?? []).map((output) =>
        output.document_type === type ? clean({ ...output, ...change }) : output,
      ),
    },
  }
}

/**
 * The PUT body. The documents are always sent as loaded: the API replaces every
 * override at once. With none at all the field is left out, which keeps them.
 */
export function overridesBody(draft: Draft, reason: string) {
  return {
    enabled_stages: draft.enabled,
    document_output_overrides: Object.keys(draft.documents).length ? draft.documents : undefined,
    reason,
  }
}

/** The loaded answer as it reads once `draft` is saved. */
export function applyDraft(effective: ApiEffectiveWorkflow, draft: Draft): ApiEffectiveWorkflow {
  const withDocuments = (stage: ApiStage) => ({
    ...stage,
    document_outputs: draft.documents[stage.id] ?? stage.document_outputs,
  })
  const all = (effective.all_stages ?? []).map(withDocuments)
  return {
    ...effective,
    all_stages: all,
    active_stages: all.filter((stage) => stage.required || draft.enabled[stage.id]),
  }
}
