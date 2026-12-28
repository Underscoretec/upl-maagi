import { deleteFile, type ApiFile } from '@/features/files/api'
import { api, ApiError, isApiError } from '@/lib/api'

/** What a receipt may be: a photo or a scan, at most 10 MB. */
export const RECEIPT_TYPES = ['image/jpeg', 'image/png', 'application/pdf']
export const RECEIPT_ACCEPT = RECEIPT_TYPES.join(',')
export const RECEIPT_MAX_BYTES = 10 * 1024 * 1024

export type ReceiptProblem = 'type' | 'size' | 'empty'

export function checkReceipt(file: File): ReceiptProblem | null {
  if (!RECEIPT_TYPES.includes(file.type)) return 'type'
  if (file.size === 0) return 'empty'
  return file.size > RECEIPT_MAX_BYTES ? 'size' : null
}

const SAFE_ID = /^[A-Za-z0-9_-]+$/
function path(id: string) {
  if (!SAFE_ID.test(id)) throw new ApiError(400, 'invalid_id', 'Invalid id')
  return encodeURIComponent(id)
}

/**
 * One receipt onto an expense: POST /files, then POST /expenses/{id}/receipts
 * {file_id}. A file the expense would not take is removed again.
 */
export async function uploadReceipt(expenseId: string, file: File) {
  if (checkReceipt(file)) throw new ApiError(400, 'invalid_receipt', 'Invalid receipt')
  const url = `/expenses/${path(expenseId)}/receipts`
  const form = new FormData()
  form.append('file', file)
  form.append('entity_type', 'expense')
  form.append('entity_id', expenseId)
  const uploaded = await api.post<{ id?: string; file?: { id?: string } }>('/files', form)
  const fileId = uploaded.id ?? uploaded.file?.id
  if (!fileId) throw new ApiError(500, 'invalid_response', 'No file id')
  try {
    await api.post(url, { file_id: fileId })
  } catch (error) {
    await deleteFile(fileId).catch(() => {})
    throw error
  }
}

/** DELETE /expenses/{id}/receipts/{file_id}. Already gone is the same outcome. */
export async function detachReceipt(expenseId: string, fileId: string) {
  try {
    await api.delete(`/expenses/${path(expenseId)}/receipts/${path(fileId)}`)
  } catch (error) {
    if (!isApiError(error) || error.status !== 404) throw error
  }
}

/** GET /files/{id}: the name, type and size behind a receipt's id. */
export async function getReceiptFile(id: string, signal?: AbortSignal) {
  const data = await api.get<ApiFile | { file: ApiFile }>(`/files/${path(id)}`, { signal })
  return 'file' in data ? data.file : data
}

export function receiptErrorKey(error: unknown): string {
  if (!isApiError(error)) return 'finance.receipts.errors.generic'
  if (error.code === 'network_error') return 'finance.receipts.errors.network'
  if (error.status === 403) return 'finance.receipts.errors.forbidden'
  if (error.status === 413) return 'finance.receipts.errors.size'
  if (error.status === 429) return 'finance.receipts.errors.rateLimited'
  return 'finance.receipts.errors.generic'
}
