import { api } from '@/lib/api'

// The API docs do not list these fields: they are taken from the Go code.
export interface ApiDocumentOutput {
  document_type: string
  template_id?: string
  enabled: boolean
  auto_send?: boolean
}

export interface ApiStage {
  id: string
  required: boolean
  label: string
  document_outputs?: ApiDocumentOutput[]
}

/** GET /settings/workflows → data[] */
export interface ApiWorkflow {
  workflow_type: string
  name: string
  module: string
  stages: ApiStage[] | null
  is_active: boolean
}

/** GET /settings/workflows/{type}/effective → data: what is on for this agency. */
export interface ApiEffectiveWorkflow {
  workflow_type: string
  all_stages: ApiStage[] | null
  active_stages: ApiStage[] | null
  universal_transitions?: string[] | null
  terminal_states?: string[] | null
  reopenable_states?: string[] | null
  suspendable_states?: string[] | null
}

export interface ApiTemplateSummary {
  id: string
  name: string
  document_type?: string
  is_active?: boolean
}

export const workflowKeys = {
  list: () => ['agency', 'workflows'] as const,
  effective: (type: string) => ['agency', 'workflows', type] as const,
  templates: () => ['agency', 'workflows', 'templates'] as const,
  config: () => ['agency', 'config'] as const,
}

export const listWorkflows = (signal?: AbortSignal) =>
  api.get<ApiWorkflow[] | null>('/settings/workflows', { signal })

export const getEffectiveWorkflow = (type: string, signal?: AbortSignal) =>
  api.get<ApiEffectiveWorkflow>(`/settings/workflows/${encodeURIComponent(type)}/effective`, {
    signal,
  })

export const listTemplates = (signal?: AbortSignal) =>
  api.get<{ templates?: ApiTemplateSummary[] | null }>('/documents/templates?limit=200', {
    signal,
  })

/** Replaces the agency's overrides for one workflow. A reason is required. */
export const saveOverrides = (
  type: string,
  body: {
    enabled_stages: Record<string, boolean>
    document_output_overrides?: Record<string, ApiDocumentOutput[]>
    reason: string
  },
) => api.put<unknown>(`/settings/workflows/${encodeURIComponent(type)}/overrides`, body)

/** GET /settings/config/effective → data: every setting as it applies to the agency. */
export const getEffectiveConfig = (signal?: AbortSignal) =>
  api.get<{ knobs?: { key: string; value?: unknown }[] | null }>('/settings/config/effective', {
    signal,
  })

/** Changes one setting. A reason is required. */
export const setConfig = (key: string, value: string, reason: string) =>
  api.patch<unknown>('/settings/config', { key, value, reason })
