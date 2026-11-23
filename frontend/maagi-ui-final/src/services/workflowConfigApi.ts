import { apiClient } from './apiClient'
import type { AxiosInstance } from 'axios'

/** Document the backend produces when a prospect/lease/etc. enters this stage.
 *  Mirrors the shape on `GET /workflows/:type/effective`. Note `enabled` on
 *  `active_stages` reflects the TENANT-EFFECTIVE setting (after overrides),
 *  while the same field on `all_stages` is the system default — the FE must
 *  read from active_stages for runtime decisions. */
export interface StageDocumentOutput {
  document_type: string
  enabled: boolean
  template_id?: string
  auto_send?: boolean
}

/** Stage label from API is an i18n key path (e.g. prospects.status.visiting). */
export interface StageConfig {
  id: string
  required: boolean
  label: string
  /** Document outputs configured for this stage. Present on responses from
   *  `/workflows/:type/effective` (both all_stages and active_stages). */
  document_outputs?: StageDocumentOutput[]
}

export interface WorkflowDefinitionSummary {
  workflow_type: string
  name: string
  module: string
  version: number
  stages: StageConfig[]
  is_active: boolean
}

export interface EffectiveWorkflowResponse {
  workflow_type: string
  name: string
  module: string
  all_stages: StageConfig[]
  active_stages: StageConfig[]
  universal_transitions: string[]
  terminal_states: string[]
  reopenable_states?: string[]
  suspendable_states?: string[]
}

interface ApiResponse<T> {
  success: boolean
  message?: string
  data: T
}

class WorkflowConfigApiService {
  private client: AxiosInstance

  constructor() {
    this.client = apiClient
  }

  async listWorkflows(): Promise<WorkflowDefinitionSummary[]> {
    const response = await this.client.get<ApiResponse<WorkflowDefinitionSummary[]>>('/workflows')
    return response.data.data
  }

  async getEffectiveWorkflow(workflowType: string): Promise<EffectiveWorkflowResponse> {
    const response = await this.client.get<ApiResponse<EffectiveWorkflowResponse>>(
      `/workflows/${encodeURIComponent(workflowType)}/effective`,
    )
    return response.data.data
  }

  async saveOverrides(workflowType: string, enabledStages: Record<string, boolean>): Promise<void> {
    await this.client.put<ApiResponse<unknown>>(
      `/workflows/${encodeURIComponent(workflowType)}/overrides`,
      { enabled_stages: enabledStages },
    )
  }

  /**
   * In-flight + resolved cache for the effective workflow. The endpoint is
   * agency-wide so we only need to fetch it once per page load; multiple
   * consumers (prospect detail, lease detail, etc.) share the same promise.
   */
  private effectiveCache = new Map<string, Promise<EffectiveWorkflowResponse>>()

  /** Cached variant. Returns the same in-flight promise to coalescing callers. */
  async getEffectiveWorkflowCached(workflowType: string): Promise<EffectiveWorkflowResponse> {
    const cached = this.effectiveCache.get(workflowType)
    if (cached) return cached
    const promise = this.getEffectiveWorkflow(workflowType).catch((err) => {
      // Bust on failure so the next call retries instead of memoizing the rejection.
      this.effectiveCache.delete(workflowType)
      throw err
    })
    this.effectiveCache.set(workflowType, promise)
    return promise
  }

  /** Reset the cache — call from logout / tenant switch. */
  clearEffectiveCache(): void {
    this.effectiveCache.clear()
  }

  /**
   * Returns the EFFECTIVE (tenant-resolved) enabled flag for a doc-output on
   * a given stage. Always reads from `active_stages` because `all_stages`
   * carries the system default, not the tenant override — that's the bug
   * Serge flagged. Returns `false` if anything along the chain is missing
   * (workflow unknown, stage not in active list, doc not configured).
   */
  async isDocumentOutputEnabled(
    workflowType: string,
    stageId: string,
    documentType: string,
  ): Promise<boolean> {
    try {
      const eff = await this.getEffectiveWorkflowCached(workflowType)
      const stage = eff.active_stages.find((s) => s.id === stageId)
      if (!stage) return false
      const out = (stage.document_outputs ?? []).find((o) => o.document_type === documentType)
      return !!out?.enabled
    } catch {
      return false
    }
  }
}

export const workflowConfigApi = new WorkflowConfigApiService()
