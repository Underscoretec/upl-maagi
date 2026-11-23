import { apiClient } from './apiClient'
import type {
  OwnerGroup,
  OwnerGroupMember,
  PaginatedOwnerGroups,
  CreateOwnerGroupInput,
  UpdateOwnerGroupInput,
  OwnerGroupFilters,
} from '@/types/owner'

interface ApiResponse<T> {
  success: boolean
  message: string
  data: T
}

export const ownerGroupApi = {
  async listGroups(filters?: OwnerGroupFilters): Promise<PaginatedOwnerGroups> {
    const params: Record<string, string | number | undefined> = {}
    if (filters?.page != null) params.page = filters.page
    if (filters?.limit != null) params.limit = filters.limit
    if (filters?.search) params.search = filters.search
    if (filters?.group_type) params.group_type = filters.group_type
    if (filters?.status) params.status = filters.status
    if (filters?.sort_by) params.sort_by = filters.sort_by
    if (filters?.sort_order) params.sort_order = filters.sort_order

    const response = await apiClient.get<ApiResponse<PaginatedOwnerGroups>>('/owners/groups', { params })
    const raw = response.data?.data ?? response.data
    return {
      groups: raw.groups ?? [],
      total: raw.total ?? 0,
      page: raw.page ?? 1,
      limit: raw.limit ?? 10,
      total_pages: raw.total_pages ?? 1,
      has_next: raw.has_next ?? false,
      has_previous: raw.has_previous ?? false,
    }
  },

  async getGroup(groupId: string): Promise<OwnerGroup> {
    const response = await apiClient.get<ApiResponse<OwnerGroup>>(`/owners/groups/${groupId}`)
    const raw = response.data?.data ?? response.data
    return raw as OwnerGroup
  },

  async createGroup(input: CreateOwnerGroupInput): Promise<OwnerGroup> {
    const response = await apiClient.post<ApiResponse<OwnerGroup>>('/owners/groups', input)
    const raw = response.data?.data ?? response.data
    return raw as OwnerGroup
  },

  async updateGroup(groupId: string, input: UpdateOwnerGroupInput): Promise<OwnerGroup> {
    const response = await apiClient.put<ApiResponse<OwnerGroup>>(`/owners/groups/${groupId}`, input)
    const raw = response.data?.data ?? response.data
    return raw as OwnerGroup
  },

  async archiveGroup(groupId: string): Promise<void> {
    await apiClient.delete(`/owners/groups/${groupId}`)
  },

  async addMembers(groupId: string, ownerIds: string[]): Promise<{ added_count: number; members: OwnerGroupMember[] }> {
    const response = await apiClient.post<ApiResponse<{ added_count: number; members: OwnerGroupMember[] }>>(
      `/owners/groups/${groupId}/members`,
      { owner_ids: ownerIds },
    )
    const raw = response.data?.data ?? response.data
    return {
      added_count: (raw as { added_count?: number }).added_count ?? 0,
      members: (raw as { members?: OwnerGroupMember[] }).members ?? [],
    }
  },

  async removeMember(groupId: string, ownerId: string): Promise<void> {
    await apiClient.delete(`/owners/groups/${groupId}/members/${ownerId}`)
  },
}
