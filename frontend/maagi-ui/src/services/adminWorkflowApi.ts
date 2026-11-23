export interface StageConfig {
  id: string
  required: boolean
  label: string
}

export interface WorkflowDefinition {
  id: string
  workflow_type: string
  name: string
  module: string
  version: number
  stages: StageConfig[]
  universal_transitions: string[]
  terminal_states: string[]
  reopenable_states?: string[]
  suspendable_states?: string[]
  is_active: boolean
  created_at: string
  updated_at: string
}

export interface CreateWorkflowDefinitionRequest {
  workflow_type: string
  name: string
  module: string
  stages: StageConfig[]
  universal_transitions?: string[]
  terminal_states?: string[]
  reopenable_states?: string[]
  suspendable_states?: string[]
  is_active: boolean
}

export type UpdateWorkflowDefinitionRequest = CreateWorkflowDefinitionRequest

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
    Accept: 'application/json'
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
    throw new Error(`API request failed: ${response.status} ${response.statusText}`)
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

class AdminWorkflowApiService {
  async listAll(): Promise<WorkflowDefinition[]> {
    return apiFetch<WorkflowDefinition[]>('/admin/config/workflow-definitions')
  }

  async getById(id: string): Promise<WorkflowDefinition> {
    return apiFetch<WorkflowDefinition>(`/admin/config/workflow-definitions/${id}`)
  }

  async create(def: CreateWorkflowDefinitionRequest): Promise<WorkflowDefinition> {
    return apiFetch<WorkflowDefinition>('/admin/config/workflow-definitions', {
      method: 'POST',
      body: JSON.stringify(def)
    })
  }

  async update(id: string, def: UpdateWorkflowDefinitionRequest): Promise<WorkflowDefinition> {
    return apiFetch<WorkflowDefinition>(`/admin/config/workflow-definitions/${id}`, {
      method: 'PUT',
      body: JSON.stringify(def)
    })
  }

  async remove(id: string): Promise<void> {
    return apiFetch<void>(`/admin/config/workflow-definitions/${id}`, {
      method: 'DELETE'
    })
  }
}

export const adminWorkflowApi = new AdminWorkflowApiService()
