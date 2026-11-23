/**
 * F2a Collections workspace API — a read-only view of incoming payments
 * (financial.payments) with header KPIs and a derived clearance_state per
 * row, in one round trip.
 *
 * Backend: internal/modules/financial/presentation/handlers/collections_handler.go
 * Permission: collections:view.
 */

import type { AxiosResponse } from 'axios'
import { apiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'
import type { CollectionsPage, CollectionsListFilters } from '@/types/collections'
import { EMPTY_COLLECTIONS_KPI } from '@/types/collections'

export class CollectionsService {
  private readonly baseUrl = '/collections'

  /**
   * List Collections workspace rows for the given tab/search/channel/date
   * filters (all server-side — `total` reflects the filtered set, not just
   * the loaded page). Coalesces a possibly-null `items` array — Go nil
   * slices serialize as JSON `null` — and backfills `kpis` defensively in
   * case a bucket is omitted.
   */
  async list(filters?: CollectionsListFilters): Promise<CollectionsPage> {
    const response: AxiosResponse<ApiResponse<CollectionsPage>> = await apiClient.get(this.baseUrl, {
      params: filters,
    })
    const data = handleApiResponse(response)
    return {
      kpis: {
        received_this_month: data?.kpis?.received_this_month ?? EMPTY_COLLECTIONS_KPI,
        in_transit: data?.kpis?.in_transit ?? EMPTY_COLLECTIONS_KPI,
        to_be_matched: data?.kpis?.to_be_matched ?? EMPTY_COLLECTIONS_KPI,
        reconciled: data?.kpis?.reconciled ?? EMPTY_COLLECTIONS_KPI,
        ready_to_pay: data?.kpis?.ready_to_pay ?? EMPTY_COLLECTIONS_KPI,
      },
      items: data?.items ?? [],
      total: data?.total ?? 0,
      page: data?.page ?? 1,
      page_size: data?.page_size ?? (filters?.page_size ?? 20),
      total_pages: data?.total_pages ?? 0,
    }
  }
}

export const collectionsService = new CollectionsService()
