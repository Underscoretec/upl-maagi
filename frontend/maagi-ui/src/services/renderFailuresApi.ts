/**
 * Documents whose PDF could not be rendered (the render job failed every
 * attempt). Agency admins see them in the Documents hub and can retry them.
 */
import { apiClient, handleApiResponse } from './apiClient'

export interface RenderFailure {
  id: string
  /** invoice_notice | payment_receipt | owner_statement | rental_document */
  kind: string
  entity_id: string
  variant?: string
  /** What the agency recognises the document by: an invoice, receipt or statement number. */
  label: string
  /** render_timeout | render_failed | render_unknown_kind */
  error_code: string
  attempts: number
  failed_at: string
  retried_at?: string
}

export const renderFailuresApi = {
  async list(): Promise<RenderFailure[]> {
    const res = await apiClient.get('/documents/render_failures')
    return handleApiResponse<RenderFailure[] | null>(res) ?? []
  },

  /** Queue the document's render again. */
  async retry(id: string): Promise<RenderFailure> {
    const res = await apiClient.patch(`/documents/render_failures/${id}`, { action: 'retry' })
    return handleApiResponse<RenderFailure>(res)
  },
}
