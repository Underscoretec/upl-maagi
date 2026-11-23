export interface DocumentOutput {
  document_type: string
  template_id?: string
  enabled: boolean
  auto_send?: boolean
}

export interface StageConfig {
  id: string
  required: boolean
  label: string
  document_outputs?: DocumentOutput[]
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

const BASE_URL = '/api/v1'

function getAuthHeaders(): Record<string, string> {
  const token = localStorage.getItem('maagi_access_token') || localStorage.getItem('token')
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    'Accept': 'application/json'
  }
  if (token) {
    headers['Authorization'] = `Bearer ${token}`
  }
  return headers
}

async function apiFetch<T>(url: string, options?: RequestInit): Promise<T> {
  const response = await fetch(`${BASE_URL}${url}`, {
    ...options,
    headers: { ...getAuthHeaders(), ...options?.headers },
    credentials: 'include'
  })

  if (!response.ok) {
    // Surface the backend error code (e.g. CONFIG_CHANGE_REASON_REQUIRED) so callers can localize it.
    let code: string | undefined
    try {
      code = ((await response.json()) as { code?: string })?.code
    } catch {
      code = undefined
    }
    const error = new Error(`API request failed: ${response.status} ${response.statusText}`) as Error & {
      code?: string
      status?: number
    }
    error.code = code
    error.status = response.status
    throw error
  }

  if (response.status === 204) {
    return undefined as T
  }

  const json: ApiResponse<T> = await response.json()
  if (!json.success) {
    throw new Error(json.message || 'API request failed')
  }
  return json.data
}

class WorkflowConfigApiService {
  async listWorkflows(): Promise<WorkflowDefinitionSummary[]> {
    return apiFetch<WorkflowDefinitionSummary[]>('/settings/workflows')
  }

  async getEffectiveWorkflow(workflowType: string): Promise<EffectiveWorkflowResponse> {
    return apiFetch<EffectiveWorkflowResponse>(`/settings/workflows/${workflowType}/effective`)
  }

  async saveOverrides(
    workflowType: string,
    enabledStages: Record<string, boolean>,
    documentOutputOverrides: Record<string, DocumentOutput[]> | undefined,
    reason: string
  ): Promise<void> {
    await apiFetch<void>(`/settings/workflows/${workflowType}/overrides`, {
      method: 'PUT',
      body: JSON.stringify({
        enabled_stages: enabledStages,
        document_output_overrides: documentOutputOverrides || undefined,
        reason
      })
    })
  }
}

export const workflowConfigApi = new WorkflowConfigApiService()
