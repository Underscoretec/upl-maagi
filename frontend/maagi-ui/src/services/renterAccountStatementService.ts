/**
 * Renter Account Statement ledger API — the computed, live, on-demand
 * cumulative ledger (opening balance → charges → payments/credits → running
 * balance → closing balance). NOT a persisted/numbered snapshot, unlike the
 * owner statement or the per-period Rent Notice (avis).
 *
 * Backend:
 *  - Agency: GET /api/v1/renters/:id/account-statement
 *  - Renter portal self-service: GET /api/v1/renters/me/account-statement
 *  - Agency HTML preview (rendered, not persisted — no PDF):
 *    GET /api/v1/renters/:id/account-statement/preview
 *  - Renter portal HTML preview:
 *    GET /api/v1/renters/me/account-statement/preview
 *
 * See docs/proposals/agency/renter-statements-and-document-culture.md §4.
 */

import type { AxiosResponse } from 'axios'
import { apiClient, handleApiResponse } from './apiClient'
import { documentTemplatesApi } from './documentTemplatesApi'
import type { ApiResponse } from '@/types/api'
import type { RenterAccountStatementView, RenterAccountStatementQuery } from '@/types/statements'

/** Coalesce a possibly-null `transactions` array (Go nil slice -> JSON null). */
function normalize(view: RenterAccountStatementView): RenterAccountStatementView {
  return {
    ...view,
    transactions: view.transactions ?? [],
  }
}

export class RenterAccountStatementService {
  /** Agency-side: compute the account statement for a given renter. */
  async getForRenter(
    renterId: string,
    query?: RenterAccountStatementQuery
  ): Promise<RenterAccountStatementView> {
    const response: AxiosResponse<ApiResponse<RenterAccountStatementView>> = await apiClient.get(
      `/renters/${renterId}/account-statement`,
      { params: query }
    )
    return normalize(handleApiResponse(response))
  }

  /** Renter portal: compute the authenticated renter's own account statement. */
  async getMine(query?: RenterAccountStatementQuery): Promise<RenterAccountStatementView> {
    const response: AxiosResponse<ApiResponse<RenterAccountStatementView>> = await apiClient.get(
      '/renters/me/account-statement',
      { params: query }
    )
    return normalize(handleApiResponse(response))
  }

  /**
   * Agency-side: fetch the rendered (NOT persisted — no PDF) HTML preview of
   * the statement for lightweight pre-print review. Same query params as
   * getForRenter. The response is a full `text/html` document, meant to be
   * shown via an iframe `srcdoc` rather than parsed.
   */
  async getPreviewHtml(renterId: string, query?: RenterAccountStatementQuery): Promise<string> {
    const response = await apiClient.get(`/renters/${renterId}/account-statement/preview`, {
      params: query,
      responseType: 'text',
    })
    return response.data
  }

  /** Renter portal: fetch the authenticated renter's own rendered HTML preview. */
  async getMyPreviewHtml(query?: RenterAccountStatementQuery): Promise<string> {
    const response = await apiClient.get('/renters/me/account-statement/preview', {
      params: query,
      responseType: 'text',
    })
    return response.data
  }

  /**
   * Generate a one-off PDF of the computed ledger via the generic
   * document-generation flow (there is no persisted document for this live
   * view — see §4 "Decided characteristics"). Mirrors the backend assembler
   * (RenterAccountStatementAssembler): entity_ref "renter:{renterID}",
   * document_type "renter_account_statement", options forwarded via `data`
   * (lease_id/from/to — same keys as the query params above).
   *
   * Returns `documentId` (for the inline-viewer flow — see getContentBlob)
   * alongside the signed `downloadUrl`.
   */
  async generatePdf(
    renterId: string,
    renterName: string,
    query?: RenterAccountStatementQuery
  ): Promise<{ documentId: string; downloadUrl: string }> {
    const data: Record<string, string> = {}
    if (query?.lease_id) data.lease_id = query.lease_id
    if (query?.from) data.from = query.from
    if (query?.to) data.to = query.to

    const result = await documentTemplatesApi.generateDocument({
      document_type: 'renter_account_statement',
      title: renterName ? `Relevé de compte — ${renterName}` : 'Relevé de compte',
      entity_ref: `renter:${renterId}`,
      language: 'fr',
      data,
    })
    return { documentId: result.document_id, downloadUrl: result.download_url }
  }

  /**
   * Stream a generated document's PDF bytes for inline preview (same-origin
   * blob — mirrors financialApi.getRenterStatementDocumentBlob). Pair with
   * generatePdf: generate first to get `documentId`, then fetch its content.
   */
  async getContentBlob(documentId: string): Promise<Blob> {
    const response = await apiClient.get(`/documents/${documentId}/content`, {
      responseType: 'blob',
    })
    return response.data
  }
}

export const renterAccountStatementService = new RenterAccountStatementService()
