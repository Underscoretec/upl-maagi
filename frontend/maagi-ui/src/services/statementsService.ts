/**
 * Shared Statements workspace API — the party-agnostic read seam over owner
 * payout statements and renter account statements.
 *
 * Backend: internal/shared/statements (http/handler.go, http/routes.go).
 * Permission: agency_financials:view.
 * See docs/proposals/agency/renter-statements-and-document-culture.md §6.
 */

import type { AxiosResponse } from 'axios'
import { apiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'
import type { Statement, StatementsPage, StatementsListFilters, StatementPartyType } from '@/types/statements'

export class StatementsService {
  private readonly baseUrl = '/statements'

  /**
   * List statements across both parties (or scoped to one party_type/party_id).
   * `search` is a server-side text filter over party name/code across the
   * full result set (not just the loaded page) — `total_count` reflects the
   * filtered set when passed. Coalesces a possibly-null `statements` array —
   * Go nil slices serialize as JSON `null`.
   */
  async list(filters?: StatementsListFilters): Promise<StatementsPage> {
    const response: AxiosResponse<ApiResponse<StatementsPage>> = await apiClient.get(this.baseUrl, {
      params: filters,
    })
    const data = handleApiResponse(response)
    return {
      statements: data?.statements ?? [],
      total_count: data?.total_count ?? 0,
    }
  }

  /** Fetch one statement's summary by party type + id. */
  async get(partyType: StatementPartyType, id: string): Promise<Statement> {
    const response: AxiosResponse<ApiResponse<Statement>> = await apiClient.get(
      `${this.baseUrl}/${partyType}/${id}`
    )
    return handleApiResponse(response)
  }
}

export const statementsService = new StatementsService()
