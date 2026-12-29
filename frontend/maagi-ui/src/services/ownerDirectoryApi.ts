/**
 * The owners directory API: the filtered list with each owner's primary contact, the portfolio
 * summary, status changes and owner groups. All JSON is snake_case, as returned by the backend.
 */
import { apiClient } from '@/services/apiClient'
import type { DirectoryOwner, OwnerSummary } from '@/features/owners/utils/ownerDirectory'

export interface DirectoryPage {
  items: DirectoryOwner[]
  total: number
  page: number
  page_size: number
  total_pages: number
}

export interface BulkStatusResult {
  owner_id: string
  status: 'success' | 'failed'
  error?: string
}

export interface OwnerGroupLite {
  id: string
  name: string
  description?: string
  status?: string
}

export const ownerDirectoryApi = {
  async list(params: Record<string, string | number>, signal?: AbortSignal): Promise<DirectoryPage> {
    const res = await apiClient.get('/owners', { params, signal })
    const d = res.data?.data ?? {}
    return {
      items: (d.items ?? d.owners ?? []) as DirectoryOwner[],
      total: d.total ?? 0,
      page: d.page ?? 1,
      page_size: d.page_size ?? params.page_size ?? 50,
      total_pages: d.total_pages ?? 0,
    }
  },

  async summary(): Promise<OwnerSummary> {
    const res = await apiClient.get('/owners/summary')
    const d = res.data?.data ?? {}
    return {
      total: d.total ?? 0,
      active: d.active ?? 0,
      inactive: d.inactive ?? 0,
      by_category: d.by_category ?? {},
    }
  },

  async get(id: string): Promise<DirectoryOwner> {
    const res = await apiClient.get(`/owners/${id}`)
    return (res.data?.data ?? {}) as DirectoryOwner
  },

  /** Changes the status of up to 100 owners; the answer says which succeeded. */
  async bulkStatus(ownerIds: string[], status: 'active' | 'inactive', reason?: string): Promise<BulkStatusResult[]> {
    const res = await apiClient.patch('/owners/bulk-status', { owner_ids: ownerIds, status, ...(reason ? { reason } : {}) })
    return (res.data?.data?.results ?? []) as BulkStatusResult[]
  },

  async setStatus(ownerId: string, status: 'active' | 'inactive'): Promise<void> {
    await apiClient.put(`/owners/${ownerId}`, { status })
  },

  async listGroups(): Promise<OwnerGroupLite[]> {
    const res = await apiClient.get('/owners/groups', { params: { limit: 100, status: 'active' } })
    return (res.data?.data?.groups ?? []) as OwnerGroupLite[]
  },

  /** Ids of the owners already in a group. */
  async groupMemberIds(groupId: string): Promise<string[]> {
    const res = await apiClient.get(`/owners/groups/${groupId}`)
    const d = res.data?.data ?? {}
    const members = (d.members ?? d.owners ?? d.group?.members ?? []) as Array<{ id?: string; owner_id?: string }>
    return members.map((m) => m.owner_id ?? m.id ?? '').filter(Boolean)
  },

  async addToGroup(groupId: string, ownerIds: string[]): Promise<void> {
    await apiClient.post(`/owners/groups/${groupId}/members`, { owner_ids: ownerIds })
  },
}
