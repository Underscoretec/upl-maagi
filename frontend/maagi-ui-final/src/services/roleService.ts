import { apiClient } from './apiClient'

interface ApiResponse<T> {
  success?: boolean
  data: T
  message?: string
}

/** Permission as returned by backend (role.permissions[]) */
export interface RolePermission {
  id: string
  name: string
  slug?: string
  description?: string
  category?: string
  resource?: string
  action?: string
  scope?: string
}

export interface Role {
  id: string
  name: string
  description?: string
  slug?: string
  color?: string
  permissions?: RolePermission[]
  is_system?: boolean
  tenant_id?: string
  category?: string
  ui_profile?: string
  organization_level?: number
  user_count?: number
  created_at?: string
  updated_at?: string
}

export interface RoleListResponse {
  roles: Role[]
  total?: number
}

export interface CreateRolePayload {
  name: string
  description?: string
  slug?: string
  permissions?: string[]
}

export interface UpdateRolePayload {
  name?: string
  description?: string
  permissions?: string[]
}

class RoleService {
  async listRoles(params?: { category?: string }): Promise<Role[]> {
    const response = await apiClient.get<ApiResponse<{ roles?: Role[] }>>('/roles', {
      params: params ?? {},
    })
    const data = response.data?.data ?? response.data
    const roles = data?.roles ?? (Array.isArray(data) ? data : [])
    return roles
  }

  async getRole(id: string): Promise<Role> {
    const response = await apiClient.get<ApiResponse<Role>>(`/roles/${id}`)
    return (response.data?.data ?? response.data) as Role
  }

  /** Get permissions for a role (GET /api/v1/roles/:id/permissions). */
  async getRolePermissions(roleId: string): Promise<RolePermission[]> {
    const response = await apiClient.get<ApiResponse<{ permissions?: RolePermission[] }>>(
      `/roles/${roleId}/permissions`,
    )
    const data = response.data?.data ?? response.data
    const list = (data as { permissions?: RolePermission[] })?.permissions
    return Array.isArray(list) ? list : []
  }

  async createRole(payload: CreateRolePayload): Promise<Role> {
    const response = await apiClient.post<ApiResponse<Role>>('/roles', {
      name: payload.name,
      description: payload.description ?? '',
      slug: payload.slug ?? payload.name?.toLowerCase().replace(/\s+/g, '_'),
      permissions: payload.permissions ?? [],
    })
    return (response.data?.data ?? response.data) as Role
  }

  async updateRole(id: string, payload: UpdateRolePayload): Promise<Role> {
    const response = await apiClient.put<ApiResponse<Role>>(`/roles/${id}`, payload)
    return (response.data?.data ?? response.data) as Role
  }

  async deleteRole(id: string): Promise<void> {
    await apiClient.delete(`/roles/${id}`)
  }

  async getRoleHierarchy(): Promise<unknown> {
    const response = await apiClient.get<ApiResponse<unknown>>('/roles/hierarchy')
    return response.data?.data ?? response.data
  }
}

export const roleService = new RoleService()
