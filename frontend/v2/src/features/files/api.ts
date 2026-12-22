import { api } from '@/lib/api'

/** A stored file as GET /files sends it (files/domain/file.go): what the lists show. */
export interface ApiFile {
  id: string
  original_name: string
  file_name: string
  file_size: number
  mime_type: string
  uploaded_at: string
}

export interface EntityFilesQuery {
  entityType: string
  entityId: string
  /** Kinds of document: rent_notices, invoices, receipts, statements. */
  types?: string[]
  excludeTypes?: string[]
}

export const fileKeys = {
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

/** GET /files/:id/download with the session's token, saved under the file's name. */
export async function downloadFile(file: ApiFile) {
  const blob = await api.blob(`/files/${encodeURIComponent(file.id)}/download`)
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = file.original_name || file.file_name
  link.click()
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}
