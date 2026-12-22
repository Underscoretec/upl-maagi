import { api, isApiError } from '@/lib/api'
import type { ApiImportJob, ImportEntityType } from './types'

/**
 * CSV imports (import/interfaces/http/handlers/import_handler_v2.go): a job is
 * created from the file and runs in the background; its status is read until
 * it has finished.
 */

export const importKeys = {
  job: (id: string) => ['imports', 'jobs', id] as const,
}

/** The CSV the import reads, with its columns: GET /imports/templates/:type/download. */
export function downloadImportTemplate(type: ImportEntityType) {
  return api.blob(`/imports/templates/${type}/download`)
}

/**
 * POST /imports/jobs (multipart: file, entity_type) → 202 { job: { id, … } }.
 * Rows already known are skipped and a bad row does not stop the others, as
 * in the old app (skip_duplicates, continue_on_error).
 */
export async function createImportJob(type: ImportEntityType, file: File) {
  const form = new FormData()
  form.append('file', file)
  form.append('entity_type', type)
  form.append('skip_duplicates', 'true')
  form.append('continue_on_error', 'true')
  const data = await api.post<{ job: { id: string } }>('/imports/jobs', form)
  return data.job.id
}

/** GET /imports/jobs/:id → the job's progress and, once done, its results. */
export function getImportJob(id: string, signal?: AbortSignal) {
  return api.get<ApiImportJob>(`/imports/jobs/${encodeURIComponent(id)}`, { signal })
}

export const isImportFinished = (job?: ApiImportJob | null) =>
  job?.status === 'completed' || job?.status === 'failed'

/** The i18n key for a failed upload. */
export function importErrorKey(error: unknown): string {
  if (isApiError(error)) {
    if (error.status === 403) return 'imports.errors.forbidden'
    if (error.status === 413) return 'imports.errors.tooLarge'
    if (error.status === 400) return 'imports.errors.badFile'
    if (error.code === 'network_error') return 'imports.errors.network'
  }
  return 'imports.errors.upload'
}
