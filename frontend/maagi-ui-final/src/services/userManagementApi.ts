import { apiClient } from './apiClient'

interface ApiResponse<T> {
  success?: boolean
  data: T
  message?: string
}

export interface BackendUser {
  id: string
  email: string
  first_name: string
  last_name: string
  phone?: string
  user_type?: string
  status?: string
  tenant_id?: string
  /** Backend may return roles as string[] (role names) or { id, name, slug }[] */
  roles?: string[] | { id: string; name: string; slug?: string }[]
  primary_role?: string
  ui_profile?: string
  last_login_at?: string
  email_verified_at?: string
  preferred_language?: string
  created_at?: string
  updated_at?: string
  [key: string]: unknown
}

export interface UserListResponse {
  users: BackendUser[]
  total: number
  page?: number
  page_size?: number
}

/** Raw API list shape: { data: User[], pagination: { limit, page, total, total_pages } } */
interface UserListApiShape {
  data?: BackendUser[]
  pagination?: { limit?: number; page?: number; total?: number; total_pages?: number }
  users?: BackendUser[]
  total?: number
  page?: number
  page_size?: number
}

export interface CreateUserPayload {
  email: string
  first_name: string
  last_name: string
  phone?: string
  user_type?: string
  role_ids?: string[]
  send_invitation?: boolean
}

export interface UpdateUserPayload {
  first_name?: string
  last_name?: string
  phone?: string
  user_type?: string
  role_ids?: string[]
  status?: string
}

class UserManagementApiService {
  async listUsers(params?: {
    page?: number
    page_size?: number
    limit?: number
    status?: string
    search?: string
  }): Promise<UserListResponse> {
    const query: Record<string, number | string | undefined> = { ...(params ?? {}) }
    if (query.page_size != null && query.limit == null) query.limit = query.page_size
    const response = await apiClient.get<ApiResponse<UserListApiShape>>('/users', {
      params: query,
    })
    const raw = response.data?.data ?? response.data
    if (!raw || typeof raw !== 'object') {
      return { users: [], total: 0, page: 1, page_size: 10 }
    }
    const inner = raw as UserListApiShape
    const users = inner.data ?? inner.users ?? []
    const pagination = inner.pagination
    const total = pagination?.total ?? inner.total ?? users.length
    const page = pagination?.page ?? inner.page ?? 1
    const page_size = pagination?.limit ?? inner.page_size ?? 10
    return {
      users: Array.isArray(users) ? users : [],
      total: Number(total),
      page: Number(page),
      page_size: Number(page_size),
    }
  }

  async getUser(id: string): Promise<BackendUser> {
    const response = await apiClient.get<ApiResponse<BackendUser>>(`/users/${id}`)
    return (response.data?.data ?? response.data) as BackendUser
  }

  async createUser(payload: CreateUserPayload): Promise<BackendUser> {
    const body = {
      email: payload.email,
      first_name: payload.first_name,
      last_name: payload.last_name,
      phone: payload.phone,
      user_type: payload.user_type ?? 'manager',
      role_ids: payload.role_ids ?? [],
      send_invitation: payload.send_invitation ?? true,
    }
    const response = await apiClient.post<ApiResponse<BackendUser>>('/users', body)
    return (response.data?.data ?? response.data) as BackendUser
  }

  async updateUser(id: string, payload: UpdateUserPayload): Promise<BackendUser> {
    const body = {
      first_name: payload.first_name,
      last_name: payload.last_name,
      phone: payload.phone,
      status: payload.status,
      role_ids: payload.role_ids,
    }
    const response = await apiClient.patch<ApiResponse<BackendUser>>(`/users/${id}`, body)
    return (response.data?.data ?? response.data) as BackendUser
  }

  async deleteUser(id: string): Promise<void> {
    await apiClient.delete(`/users/${id}`)
  }
}

export const userManagementApi = new UserManagementApiService()
