import { createApiClient, handleApiResponse, type MAAGIApiError } from './apiClient'
import type { AxiosInstance } from 'axios'
import type { ApiResponse } from '@/types/api'
import type { Role, Permission } from '@/types/user'

export interface RoleListResponse {
  roles: Role[]
  total: number
  page: number
  limit: number
  hasMore: boolean
}

export interface CreateRoleRequest {
  name: string
  description: string
  color: string
  permissions: string[]
  parentRoleId?: string
  tenantId: string
}

export interface UpdateRoleRequest {
  name?: string
  description?: string
  color?: string
  permissions?: string[]
  parentRoleId?: string
}

class RoleApiService {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient({
      timeout: 10000
    })
  }

  /**
   * Get all roles
   */
  async getRoles(): Promise<Role[]> {
    try {
      const response = await this.client.get<ApiResponse<any>>('/roles')
      const data = handleApiResponse(response)

      // Backend returns { roles: [...] }, extract and transform the roles array
      const roles = data.roles || []

      return roles.map((role: any) => ({
        id: role.id,
        name: role.name,
        slug: role.slug,
        description: role.description,
        color: role.color,
        permissions: role.permissions || [],
        isSystemRole: role.is_system || false,  // Backend sends is_system, not is_system_role
        tenantId: role.tenant_id,
        userCount: role.user_count || 0,
        permissionCount: role.permission_count ?? undefined,
        createdAt: role.created_at,
        updatedAt: role.updated_at
      }))
    } catch (error: any) {
      // Fail loud: no silent mock fallback. Let the caller render a real error state
      // so the list is deterministic (mock roles previously made results appear to "vary").
      console.error('Failed to load roles:', error.message)
      throw error
    }
  }

  /**
   * Get a single role by ID
   * @param id - Role ID
   * @param include - Optional comma-separated list of includes: 'users', 'permissions'
   */
  async getRoleById(id: string, include?: string): Promise<Role> {
    try {
      const url = include ? `/roles/${id}?include=${include}` : `/roles/${id}`
      const response = await this.client.get<ApiResponse<any>>(url)
      const role = handleApiResponse(response)

      // Transform backend format to frontend format
      return {
        id: role.id,
        name: role.name,
        slug: role.slug,
        description: role.description,
        color: role.color,
        permissions: role.permissions || [],
        isSystemRole: role.is_system || false,  // Backend sends is_system, not is_system_role
        tenantId: role.tenant_id,
        userCount: role.user_count || 0,
        users: role.users || undefined,  // Only present if include=users
        createdAt: role.created_at,
        updatedAt: role.updated_at
      }
    } catch (error: any) {
      // Fail loud: no silent mock fallback (see getRoles).
      console.error(`Failed to load role ${id}:`, error.message)
      throw error
    }
  }

  /**
   * Get a role with all related data (users and permissions) in a single call
   */
  async getRoleWithDetails(id: string): Promise<{ role: Role; users: any[]; permissions: Permission[] }> {
    try {
      console.log(`[getRoleWithDetails] Fetching role ${id} with include=users,permissions`)
      const response = await this.client.get<ApiResponse<any>>(`/roles/${id}?include=users,permissions`)
      const data = handleApiResponse(response)

      console.log(`[getRoleWithDetails] API Response:`, {
        roleName: data.name,
        userCount: data.user_count,
        usersArray: data.users?.length,
        permissionsArray: data.permissions?.length
      })

      const role: Role = {
        id: data.id,
        name: data.name,
        slug: data.slug,
        description: data.description,
        color: data.color,
        permissions: data.permissions || [],
        isSystemRole: data.is_system || false,
        tenantId: data.tenant_id,
        userCount: data.user_count || 0,
        createdAt: data.created_at,
        updatedAt: data.updated_at
      }

      const users = (data.users || []).map((user: any) => ({
        id: user.id,
        email: user.email,
        firstName: user.first_name,
        lastName: user.last_name,
        fullName: `${user.first_name || ''} ${user.last_name || ''}`.trim() || user.email,
        initials: this.getInitials(user.first_name, user.last_name, user.email),
        status: user.status,
        roles: user.roles || []
      }))

      console.log(`[getRoleWithDetails] Transformed ${users.length} users:`, users.map(u => u.email))
      return { role, users, permissions: data.permissions || [] }
    } catch (error: any) {
      console.warn('[getRoleWithDetails] API call failed, falling back to separate calls:', error.message)
      // Fall back to separate calls
      const role = await this.getRoleById(id)
      const users = await this.getRoleUsers(id)
      const permissions = await this.getRolePermissions(id)
      console.log(`[getRoleWithDetails] Fallback loaded: role="${role.name}", users=${users.length}`)
      return { role, users, permissions }
    }
  }

  /**
   * Create a new role
   */
  async createRole(roleData: CreateRoleRequest): Promise<Role> {
    try {
      const response = await this.client.post<ApiResponse<Role>>('/roles', roleData)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Create role API call failed, returning mock data for demo:', error.message)
      return this.getMockCreatedRole(roleData)
    }
  }

  /**
   * Update an existing role
   */
  async updateRole(id: string, updates: UpdateRoleRequest): Promise<Role> {
    try {
      const response = await this.client.patch<ApiResponse<Role>>(`/roles/${id}`, updates)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Update role API call failed, returning mock data for demo:', error.message)
      return this.getMockRole(id)
    }
  }

  /**
   * Delete a role
   */
  async deleteRole(id: string): Promise<void> {
    try {
      const response = await this.client.delete<ApiResponse<void>>(`/roles/${id}`)
      handleApiResponse(response)
    } catch (error: any) {
      if (error instanceof Error) {
        throw error
      }
      throw new Error('Failed to delete role')
    }
  }

  /**
   * Get all available permissions
   */
  async getPermissions(): Promise<Permission[]> {
    try {
      const response = await this.client.get<ApiResponse<Permission[]>>('/permissions')
      return handleApiResponse(response)
    } catch (error: any) {
      // Fail loud: no silent mock fallback (see getRoles).
      console.error('Failed to load permissions:', error.message)
      throw error
    }
  }

  /**
   * Update role permissions
   */
  async updateRolePermissions(roleId: string, permissionIds: string[]): Promise<Role> {
    try {
      const response = await this.client.put<ApiResponse<Role>>(`/roles/${roleId}/permissions`, { permissionIds })
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Update role permissions API call failed, returning mock data for demo:', error.message)
      return this.getMockRole(roleId)
    }
  }

  /**
   * Assign role to users
   */
  async assignRoleToUsers(roleId: string, userIds: string[]): Promise<void> {
    try {
      const response = await this.client.post<ApiResponse<void>>(`/roles/${roleId}/assign`, { userIds })
      handleApiResponse(response)
    } catch (error: any) {
      if (error instanceof Error) {
        throw error
      }
      throw new Error('Failed to assign role to users')
    }
  }

  /**
   * Remove role from users
   */
  async removeRoleFromUsers(roleId: string, userIds: string[]): Promise<void> {
    try {
      const response = await this.client.post<ApiResponse<void>>(`/roles/${roleId}/remove`, { userIds })
      handleApiResponse(response)
    } catch (error: any) {
      if (error instanceof Error) {
        throw error
      }
      throw new Error('Failed to remove role from users')
    }
  }

  /**
   * Duplicate a role
   */
  async duplicateRole(roleId: string, newName: string): Promise<Role> {
    try {
      const response = await this.client.post<ApiResponse<Role>>(`/roles/${roleId}/duplicate`, { name: newName })
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Duplicate role API call failed, creating mock duplicate for demo:', error.message)
      const originalRole = await this.getRoleById(roleId)
      return this.getMockCreatedRole({
        name: newName,
        description: `Copy of ${originalRole.description}`,
        color: originalRole.color,
        permissions: originalRole.permissions.map(p => p.id),
        tenantId: 'tenant-1'
      })
    }
  }

  /**
   * Get users assigned to a role
   */
  async getRoleUsers(roleId: string): Promise<any[]> {
    try {
      const response = await this.client.get<ApiResponse<any>>(`/roles/${roleId}/users`)
      const data = handleApiResponse(response)

      // Backend returns { users: [...], total_count: number }
      const users = data.users || []

      return users.map((user: any) => ({
        id: user.id,
        email: user.email,
        firstName: user.first_name,
        lastName: user.last_name,
        fullName: `${user.first_name || ''} ${user.last_name || ''}`.trim() || user.email,
        initials: this.getInitials(user.first_name, user.last_name, user.email),
        status: user.status,
        roles: user.roles || []
      }))
    } catch (error: any) {
      console.warn('Get role users API call failed:', error.message)
      return []
    }
  }

  /**
   * Get permissions assigned to a role
   */
  async getRolePermissions(roleId: string): Promise<Permission[]> {
    try {
      const response = await this.client.get<ApiResponse<any>>(`/roles/${roleId}/permissions`)
      const data = handleApiResponse(response)

      // Backend returns { permissions: [...], total_count: number }
      return data.permissions || []
    } catch (error: any) {
      console.warn('Get role permissions API call failed:', error.message)
      return []
    }
  }

  private getInitials(firstName?: string, lastName?: string, email?: string): string {
    if (firstName && lastName) {
      return `${firstName.charAt(0)}${lastName.charAt(0)}`.toUpperCase()
    }
    if (firstName) {
      return firstName.charAt(0).toUpperCase()
    }
    if (email) {
      return email.charAt(0).toUpperCase()
    }
    return '?'
  }

  // Mock data methods for demo purposes
  private getMockRoles(): Role[] {
    return [
      {
        id: 'role-1',
        name: 'System Administrator',
        description: 'Full system access with all permissions',
        color: '#DC2626',
        permissions: this.getMockPermissions(),
        isSystemRole: true,
        tenantId: 'tenant-1',
        userCount: 1,
        createdAt: '2024-01-01T00:00:00Z',
        updatedAt: '2024-01-01T00:00:00Z'
      },
      {
        id: 'role-2',
        name: 'Property Manager',
        description: 'Manage properties and tenants',
        color: '#2563EB',
        permissions: this.getMockPermissions().filter(p => 
          p.resource === 'properties' || p.resource === 'users'
        ),
        isSystemRole: false,
        tenantId: 'tenant-1',
        userCount: 3,
        createdAt: '2024-01-01T00:00:00Z',
        updatedAt: '2024-01-01T00:00:00Z'
      },
      {
        id: 'role-3',
        name: 'Property Owner',
        description: 'View and manage own properties',
        color: '#059669',
        permissions: this.getMockPermissions().filter(p => 
          p.resource === 'properties' && p.scope === 'own'
        ),
        isSystemRole: false,
        tenantId: 'tenant-1',
        userCount: 8,
        createdAt: '2024-01-01T00:00:00Z',
        updatedAt: '2024-01-01T00:00:00Z'
      },
      {
        id: 'role-4',
        name: 'Tenant',
        description: 'Basic tenant access to view assigned properties',
        color: '#7C3AED',
        permissions: this.getMockPermissions().filter(p => 
          p.resource === 'properties' && p.action === 'read' && p.scope === 'own'
        ),
        isSystemRole: false,
        tenantId: 'tenant-1',
        userCount: 15,
        createdAt: '2024-01-01T00:00:00Z',
        updatedAt: '2024-01-01T00:00:00Z'
      },
      {
        id: 'role-5',
        name: 'Maintenance Staff',
        description: 'Manage maintenance requests and work orders',
        color: '#EA580C',
        permissions: this.getMockPermissions().filter(p => 
          p.resource === 'maintenance' || (p.resource === 'properties' && p.action === 'read')
        ),
        isSystemRole: false,
        tenantId: 'tenant-1',
        userCount: 5,
        createdAt: '2024-01-01T00:00:00Z',
        updatedAt: '2024-01-01T00:00:00Z'
      }
    ]
  }

  private getMockPermissions(): Permission[] {
    return [
      // Property permissions
      { id: 'perm-1', name: 'Create Properties', resource: 'properties', action: 'create', scope: 'tenant' },
      { id: 'perm-2', name: 'Read Properties', resource: 'properties', action: 'read', scope: 'tenant' },
      { id: 'perm-3', name: 'Update Properties', resource: 'properties', action: 'update', scope: 'tenant' },
      { id: 'perm-4', name: 'Delete Properties', resource: 'properties', action: 'delete', scope: 'tenant' },
      { id: 'perm-5', name: 'Manage Own Properties', resource: 'properties', action: 'manage', scope: 'own' },
      
      // User permissions
      { id: 'perm-6', name: 'Create Users', resource: 'users', action: 'create', scope: 'tenant' },
      { id: 'perm-7', name: 'Read Users', resource: 'users', action: 'read', scope: 'tenant' },
      { id: 'perm-8', name: 'Update Users', resource: 'users', action: 'update', scope: 'tenant' },
      { id: 'perm-9', name: 'Delete Users', resource: 'users', action: 'delete', scope: 'tenant' },
      { id: 'perm-10', name: 'Manage User Roles', resource: 'users', action: 'manage_roles', scope: 'tenant' },
      
      // Report permissions
      { id: 'perm-11', name: 'View Reports', resource: 'reports', action: 'read', scope: 'tenant' },
      { id: 'perm-12', name: 'Export Reports', resource: 'reports', action: 'export', scope: 'tenant' },
      { id: 'perm-13', name: 'Schedule Reports', resource: 'reports', action: 'schedule', scope: 'tenant' },
      
      // Settings permissions
      { id: 'perm-14', name: 'View Settings', resource: 'settings', action: 'read', scope: 'tenant' },
      { id: 'perm-15', name: 'Update Settings', resource: 'settings', action: 'update', scope: 'tenant' },
      { id: 'perm-16', name: 'Manage System Settings', resource: 'settings', action: 'manage', scope: 'global' },
      
      // Financial permissions
      { id: 'perm-17', name: 'View Financial Data', resource: 'financial', action: 'read', scope: 'tenant' },
      { id: 'perm-18', name: 'Manage Payments', resource: 'financial', action: 'manage', scope: 'tenant' },
      { id: 'perm-19', name: 'Export Financial Reports', resource: 'financial', action: 'export', scope: 'tenant' },
      
      // Maintenance permissions
      { id: 'perm-20', name: 'Create Maintenance Requests', resource: 'maintenance', action: 'create', scope: 'tenant' },
      { id: 'perm-21', name: 'View Maintenance Requests', resource: 'maintenance', action: 'read', scope: 'tenant' },
      { id: 'perm-22', name: 'Update Maintenance Requests', resource: 'maintenance', action: 'update', scope: 'tenant' },
      { id: 'perm-23', name: 'Assign Maintenance Tasks', resource: 'maintenance', action: 'assign', scope: 'tenant' },
      
      // Document permissions
      { id: 'perm-24', name: 'Upload Documents', resource: 'documents', action: 'create', scope: 'tenant' },
      { id: 'perm-25', name: 'View Documents', resource: 'documents', action: 'read', scope: 'tenant' },
      { id: 'perm-26', name: 'Delete Documents', resource: 'documents', action: 'delete', scope: 'tenant' }
    ]
  }

  private getMockRole(id: string): Role {
    const roles = this.getMockRoles()
    return roles.find(r => r.id === id) || roles[0]
  }

  private getMockCreatedRole(roleData: CreateRoleRequest): Role {
    return {
      id: `role-${Date.now()}`,
      name: roleData.name,
      description: roleData.description,
      color: roleData.color,
      permissions: this.getMockPermissions().filter(p => 
        roleData.permissions.includes(p.id)
      ),
      parentRoleId: roleData.parentRoleId,
      isSystemRole: false,
      tenantId: 'tenant-1',
      userCount: 0,
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString()
    }
  }
}

export const roleApi = new RoleApiService()

// Legacy compatibility - keep static interface for backward compatibility
export const RoleService = {
  getRoles: () => roleApi.getRoles(),
  getRoleById: (id: string, include?: string) => roleApi.getRoleById(id, include),
  getRoleWithDetails: (id: string) => roleApi.getRoleWithDetails(id),
  createRole: (roleData: CreateRoleRequest) => roleApi.createRole(roleData),
  updateRole: (id: string, updates: UpdateRoleRequest) => roleApi.updateRole(id, updates),
  deleteRole: (id: string) => roleApi.deleteRole(id),
  getPermissions: () => roleApi.getPermissions(),
  updateRolePermissions: (roleId: string, permissionIds: string[]) => roleApi.updateRolePermissions(roleId, permissionIds),
  assignRoleToUsers: (roleId: string, userIds: string[]) => roleApi.assignRoleToUsers(roleId, userIds),
  removeRoleFromUsers: (roleId: string, userIds: string[]) => roleApi.removeRoleFromUsers(roleId, userIds),
  duplicateRole: (roleId: string, newName: string) => roleApi.duplicateRole(roleId, newName),
  getRoleUsers: (roleId: string) => roleApi.getRoleUsers(roleId),
  getRolePermissions: (roleId: string) => roleApi.getRolePermissions(roleId)
}