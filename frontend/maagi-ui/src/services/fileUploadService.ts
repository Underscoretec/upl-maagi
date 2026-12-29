import { apiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'

export interface UploadFileOptions {
  entityType?: string
  entityId?: string
  category?: string
  /** Endpoint to post to; the files module by default. */
  endpoint?: string
  /** Called with 0-100 as the upload progresses. */
  onProgress?: (percent: number) => void
}

/**
 * Uploads one file as multipart form data and returns its id. Reads the id from
 * `{ file: { id } }` (files module) or `{ id }` (documents upload).
 */
export async function uploadFile(file: File, options: UploadFileOptions = {}): Promise<{ id: string }> {
  const fd = new FormData()
  fd.append('file', file)
  if (options.entityType) fd.append('entity_type', options.entityType)
  if (options.entityId) fd.append('entity_id', options.entityId)
  if (options.category) fd.append('category', options.category)
  const response = await apiClient.post<ApiResponse<{ id?: string; file?: { id?: string } }>>(options.endpoint ?? '/files', fd, {
    headers: { 'Content-Type': 'multipart/form-data' },
    onUploadProgress: options.onProgress
      ? (e) => options.onProgress?.(e.total ? Math.round((e.loaded * 100) / e.total) : 50)
      : undefined,
  })
  const data = handleApiResponse(response)
  const id = data?.file?.id ?? data?.id
  if (!id) throw new Error('upload failed')
  return { id }
}
