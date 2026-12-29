import { api } from '@/lib/api'

/*
 * Document templates: /documents/templates (cmd/api/bootstrap/modules/documents.go).
 * The API docs give only "object" bodies; the fields below are taken from the Go
 * handler (internal/modules/documents/interfaces/http/template_handler.go) and the
 * domain types (domain/template.go, domain/template_version.go).
 */

/** domain.Template */
export interface ApiTemplate {
  id: string
  tenant_id?: string
  document_type: string
  name: string
  description?: string
  category?: string
  /** "default", or a variant the generator picks on purpose ("stamped", "email"…). */
  variant?: string
  is_default: boolean
  is_active: boolean
  html_template: string
  css_content?: string
  current_version_id?: string | null
  version_number: number
  /** Read only: the platform's own templates, shared by every agency. */
  is_system_template: boolean
  based_on_template_id?: string | null
  supported_languages?: string[] | null
  created_at: string
  updated_at: string
}

export type VersionStatus = 'draft' | 'published' | 'archived'

/** domain.TemplateVersion */
export interface ApiTemplateVersion {
  id: string
  template_id: string
  version_number: number
  engine?: string
  html_template: string
  css_content?: string
  status: VersionStatus
  published_at?: string | null
  created_at: string
}

/** GET /documents/templates → data (offset/limit paging; `limit` defaults to 20). */
interface ApiTemplateList {
  templates?: ApiTemplate[] | null
  total?: number
}

/** POST /documents/templates/{id}/preview → data */
export interface ApiTemplatePreview {
  html_preview: string
  template?: ApiTemplate
  version?: ApiTemplateVersion
}

export const templateKeys = {
  all: ['agency', 'document-templates'] as const,
  list: () => [...templateKeys.all, 'list'] as const,
  detail: (id: string) => [...templateKeys.all, 'detail', id] as const,
  versions: (id: string) => [...templateKeys.all, 'versions', id] as const,
}

/** Every template the agency can see: the platform's and its own (a few dozen at most). */
export async function listAllTemplates(signal?: AbortSignal): Promise<ApiTemplate[]> {
  const data = await api.get<ApiTemplateList | null>('/documents/templates', {
    query: { limit: 200 },
    signal,
  })
  return data?.templates ?? []
}

export async function getTemplate(id: string, signal?: AbortSignal): Promise<ApiTemplate> {
  const data = await api.get<{ template: ApiTemplate }>(
    `/documents/templates/${encodeURIComponent(id)}`,
    { signal },
  )
  return data.template
}

export interface CreateTemplateBody {
  name: string
  document_type: string
  description?: string
  html_template: string
  css_content?: string
  supported_languages?: string[]
  based_on_template_id?: string
}

/** POST /documents/templates and /clone → data */
export interface ApiCreatedTemplate {
  template_id: string
  version_id: string
  version_number: number
}

/** POST …/versions and /rollback → data */
export interface ApiCreatedVersion {
  version_id: string
  version_number: number
}

/** Creates the template with its first version (a draft until published). */
export const createTemplate = (body: CreateTemplateBody) =>
  api.post<ApiCreatedTemplate>('/documents/templates', body)

export interface UpdateTemplateBody {
  name?: string
  description?: string
  is_active?: boolean
}

export const updateTemplate = (id: string, body: UpdateTemplateBody) =>
  api.put<null>(`/documents/templates/${encodeURIComponent(id)}`, body)

/** Soft delete: the template is marked inactive. */
export const deleteTemplate = (id: string) =>
  api.delete<unknown>(`/documents/templates/${encodeURIComponent(id)}`)

/**
 * A copy the agency owns, from the source's latest published version; the
 * platform's templates can only be changed this way. The copy's variant is
 * "default" (the backend does not copy it).
 */
export const cloneTemplate = (id: string, newName: string) =>
  api.post<ApiCreatedTemplate>(`/documents/templates/${encodeURIComponent(id)}/clone`, {
    new_name: newName,
  })

export async function listVersions(
  id: string,
  signal?: AbortSignal,
): Promise<ApiTemplateVersion[]> {
  const data = await api.get<{ versions?: ApiTemplateVersion[] | null }>(
    `/documents/templates/${encodeURIComponent(id)}/versions`,
    { signal },
  )
  return data?.versions ?? []
}

/** A new draft version. The handler ignores change notes, so none are sent. */
export const createVersion = (id: string, body: { html_template: string; css_content?: string }) =>
  api.post<ApiCreatedVersion>(`/documents/templates/${encodeURIComponent(id)}/versions`, body)

/** The published version is the one documents are made from. */
export const publishVersion = (id: string, versionId: string) =>
  api.post<unknown>(
    `/documents/templates/${encodeURIComponent(id)}/versions/${encodeURIComponent(versionId)}/publish`,
  )

/** A new version copied from an earlier one. */
export const rollbackTemplate = (id: string, targetVersionId: string) =>
  api.post<ApiCreatedVersion>(`/documents/templates/${encodeURIComponent(id)}/rollback`, {
    target_version_id: targetVersionId,
  })

/** The agency's documents of this type are made from this template from now on. */
export const setDefaultTemplate = (id: string) =>
  api.post<unknown>(`/documents/templates/${encodeURIComponent(id)}/set-default`)

/**
 * The server's own rendering (with the agency's brand) of the template's latest
 * published version, or its latest version when none is published.
 */
export const previewOnServer = (id: string, data: Record<string, unknown>, language: string) =>
  api.post<ApiTemplatePreview>(
    `/documents/templates/${encodeURIComponent(id)}/preview`,
    { data },
    { query: { language } },
  )
