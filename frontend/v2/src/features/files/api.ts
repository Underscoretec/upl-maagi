import { api } from '@/lib/api'

/** A stored file as GET /files sends it (files/domain/file.go): what the lists show. */
export interface ApiFile {
  id: string
  original_name: string
  file_name: string
  file_size: number
  mime_type: string
  content_type?: string
  uploaded_at: string
  /** Stands in when the server leaves `uploaded_at` empty. */
  created_at?: string
  /** User id of the uploader: only they (or an `admin`) may delete the file. */
  uploaded_by?: string
}

export interface EntityFilesQuery {
  entityType: string
  entityId: string
  /** Kinds of document: rent_notices, invoices, receipts, statements. */
  types?: string[]
  excludeTypes?: string[]
}

export const fileKeys = {
  all: ['files'] as const,
  entity: (q: EntityFilesQuery) => ['files', 'entity', q] as const,
}

/** GET /files?entity_type&entity_id&type&exclude_type → { files, total }: newest first. */
export async function listEntityFiles(q: EntityFilesQuery, signal?: AbortSignal) {
  const params = new URLSearchParams({
    entity_type: q.entityType,
    entity_id: q.entityId,
    limit: '50',
    sort: 'date',
    order: 'desc',
  })
  for (const type of q.types ?? []) params.append('type', type)
  for (const type of q.excludeTypes ?? []) params.append('exclude_type', type)
  const data = await api.get<{ files: ApiFile[] | null; total: number }>(`/files?${params}`, {
    signal,
  })
  return data.files ?? []
}

export const fileName = (file: ApiFile) => file.original_name || file.file_name

/** GET /files/:id/download with the session's token: the token never goes in a URL. */
export function fetchFileContent(file: ApiFile, signal?: AbortSignal) {
  return api.blob(`/files/${encodeURIComponent(file.id)}/download`, { signal })
}

/** Saves the file under its own name. */
export async function downloadFile(file: ApiFile) {
  const blob = await fetchFileContent(file)
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = fileName(file)
  link.click()
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}

/** DELETE /files/:id: removes the stored file and its record. Permanent. */
export function deleteFile(id: string) {
  return api.delete(`/files/${encodeURIComponent(id)}`)
}
