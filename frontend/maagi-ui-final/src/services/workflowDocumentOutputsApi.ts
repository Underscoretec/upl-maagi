/**
 * Workflow Document Outputs API.
 * Backend: GET/PUT /api/v1/documents/workflow-outputs/:workflowType[/stages/:stageId]
 *
 * Each workflow stage may produce one or more documents on entry. The agency
 * picks which document types are emitted, whether they auto-send, and an
 * optional explicit template (otherwise the system smart-selects).
 */
import { apiClient } from './apiClient'

export interface DocumentOutput {
  document_type: string
  template_id?: string
  enabled: boolean
  auto_send?: boolean
}

export interface StageWithOutputs {
  stage_id: string
  stage_label: string
  required: boolean
  document_outputs: DocumentOutput[]
}

function unwrap<T>(payload: unknown): T {
  const p = payload as { data?: { data?: T } | T } | T
  const inner = (p as { data?: unknown })?.data
  if (inner && typeof inner === 'object' && 'data' in (inner as object)) {
    return (inner as { data: T }).data
  }
  return (inner as T) ?? (payload as T)
}

export async function getWorkflowOutputs(workflowType: string): Promise<StageWithOutputs[]> {
  const res = await apiClient.get(`/documents/workflow-outputs/${workflowType}`)
  const body = unwrap<StageWithOutputs[] | { stages?: StageWithOutputs[] }>(res)
  if (Array.isArray(body)) return body
  return body?.stages ?? []
}

export async function updateStageOutputs(
  workflowType: string,
  stageId: string,
  outputs: DocumentOutput[],
): Promise<void> {
  await apiClient.put(
    `/documents/workflow-outputs/${workflowType}/stages/${stageId}`,
    { document_outputs: outputs },
  )
}

export const workflowDocumentOutputsApi = {
  getWorkflowOutputs,
  updateStageOutputs,
}
