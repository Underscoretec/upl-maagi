import { createApiClient, handleApiResponse, buildQueryParams, type MAAGIApiError } from './apiClient'
import type { AxiosInstance } from 'axios'
import type { ApiResponse, PaginatedResponse } from '@/types/api'

// Enhanced User Management Types
export interface BackendUser {
  id: string
  email: string
  first_name: string
  last_name: string
  phone?: string
  user_type: 'admin' | 'manager' | 'owner' | 'renter'
  status: 'active' | 'inactive' | 'pending' | 'suspended' | 'invited'
  tenant_id: string
  roles: BackendRole[]
  permissions?: Record<string, string[]>
  profile?: {
    avatar?: string
    bio?: string
    website?: string
    social_links?: {
      linkedin?: string
      twitter?: string
    }
    address?: {
      street?: string
      city?: string
      state?: string
      postal_code?: string
      country?: string
    }
  }
  notifications?: {
    email: boolean
    sms: boolean
    push: boolean
    marketing: boolean
    security: boolean
  }
  security?: {
    two_factor_enabled: boolean
    last_password_change?: string
    password_expiry_days: number
    session_timeout_minutes: number
    max_login_attempts: number
    login_notifications: boolean
  }
  ui_profile?: string
  last_login_at?: string
  last_active_at?: string
  login_count: number
  created_at: string
  updated_at: string
}

export interface BackendRole {
  id: string
  name: string
  slug: string
  description: string
  color: string
  category?: string
  permissions: BackendPermission[]
  is_system_role: boolean
  tenant_id: string
  user_count: number
  created_at: string
  updated_at: string
}

export interface BackendPermission {
  id: string
  name: string
  resource: string
  action: string
  scope: 'global' | 'tenant' | 'user'
}

export interface CreateUserPayload {
  email: string
  first_name: string
  last_name: string
  phone?: string
  user_type: string
  role_ids: string[]
  profile?: any
  notifications?: any
  send_invitation?: boolean
}

export interface UpdateUserPayload {
  first_name?: string
  last_name?: string
  phone?: string
  user_type?: string
  role_ids?: string[]
  status?: string
  profile?: any
  notifications?: any
}

export interface UserListResponse {
  users: BackendUser[]
  total: number
  page: number
  page_size: number
  has_more: boolean
}

export interface BulkUserOperation {
  user_ids: string[]
  operation: 'activate' | 'deactivate' | 'suspend' | 'delete' | 'assign_role'
  role_id?: string // For assign_role operation
}

class UserManagementApiService {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient({
      timeout: 15000
    })
  }

  // Transform frontend format to backend format
  private transformUserToBackend(frontendUser: any): CreateUserPayload {
    return {
      email: frontendUser.email,
      first_name: frontendUser.firstName,
      last_name: frontendUser.lastName,
      phone: frontendUser.phone,
      user_type: frontendUser.userType,
      role_ids: frontendUser.roleIds,
      profile: frontendUser.profile,
      notifications: frontendUser.notifications,
      send_invitation: frontendUser.sendInvitation
    }
  }

  // Transform backend format to frontend format
  private transformUserFromBackend(backendUser: BackendUser): any {
    return {
      id: backendUser.id,
      email: backendUser.email,
      firstName: backendUser.first_name,
      lastName: backendUser.last_name,
      phone: backendUser.phone,
      userType: backendUser.user_type,
      status: backendUser.status,
      tenantId: backendUser.tenant_id,
      roles: backendUser.roles?.map(role => ({
        id: role.id,
        name: role.name,
        slug: role.slug,
        description: role.description,
        color: role.color,
        permissions: role.permissions,
        isSystemRole: role.is_system_role,
        tenantId: role.tenant_id,
        userCount: role.user_count,
        createdAt: role.created_at,
        updatedAt: role.updated_at
      })) || [],
      permissions: backendUser.permissions || {},
      profile: backendUser.profile ? {
        avatar: backendUser.profile.avatar,
        bio: backendUser.profile.bio,
        website: backendUser.profile.website,
        socialLinks: backendUser.profile.social_links,
        address: backendUser.profile.address ? {
          street: backendUser.profile.address.street,
          city: backendUser.profile.address.city,
          state: backendUser.profile.address.state,
          postalCode: backendUser.profile.address.postal_code,
          country: backendUser.profile.address.country
        } : undefined
      } : {},
      notifications: backendUser.notifications || {
        email: true,
        sms: false,
        push: true,
        marketing: false,
        security: true
      },
      security: backendUser.security ? {
        twoFactorEnabled: backendUser.security.two_factor_enabled,
        lastPasswordChange: backendUser.security.last_password_change,
        passwordExpiryDays: backendUser.security.password_expiry_days,
        sessionTimeoutMinutes: backendUser.security.session_timeout_minutes,
        maxLoginAttempts: backendUser.security.max_login_attempts,
        loginNotifications: backendUser.security.login_notifications
      } : undefined,
      uiProfile: backendUser.ui_profile,
      lastLoginAt: backendUser.last_login_at,
      lastActiveAt: backendUser.last_active_at,
      loginCount: backendUser.login_count,
      createdAt: backendUser.created_at,
      updatedAt: backendUser.updated_at,
      fullName: `${backendUser.first_name} ${backendUser.last_name}`,
      initials: `${backendUser.first_name[0]}${backendUser.last_name[0]}`.toUpperCase(),
      isOnline: false // Would need real-time data for this
    }
  }

  // API Methods
  async getUsers(filters?: any, sort?: any, page = 1, limit = 20): Promise<any> {
    try {
      const queryParams = buildQueryParams({
        page: page.toString(),
        limit: limit.toString(),
        sort_field: sort?.field || 'created_at',
        sort_direction: sort?.direction || 'desc',
        search: filters?.search,
        user_type: filters?.userType?.join(','),
        status: filters?.status?.join(','),
        roles: filters?.roles?.join(',')
      })

      const response = await this.client.get<ApiResponse<any>>(`/users?${queryParams}`)
      const backendData = handleApiResponse(response)

      // New format: backendData.items, backendData.total, backendData.page, backendData.page_size, backendData.total_pages
      // Legacy format: backendData.data (array), backendData.pagination.{total, page, limit, total_pages}
      const pagination = backendData.pagination || {}
      const users = backendData.items || backendData.data || []
      const total = backendData.total || pagination.total || 0
      const currentPage = backendData.page || pagination.page || page
      const pageSize = backendData.page_size || pagination.limit || limit
      const totalPages = backendData.total_pages || pagination.total_pages || 0

      return {
        users: users.map((user: BackendUser) => this.transformUserFromBackend(user)),
        total,
        page: currentPage,
        limit: pageSize,
        hasMore: totalPages > 0 ? currentPage < totalPages : false
      }
    } catch (error: any) {
      console.warn('Users API call failed, using fallback method:', error.message)
      throw error // Let the UserService handle the fallback
    }
  }

  async getUserById(id: string): Promise<any> {
    try {
      const response = await this.client.get<ApiResponse<BackendUser>>(`/users/${id}`)
      const backendUser = handleApiResponse(response)
      return this.transformUserFromBackend(backendUser)
    } catch (error: any) {
      console.warn('Get user API call failed:', error.message)
      throw error
    }
  }

  async createUser(userData: any): Promise<any> {
    try {
      const backendPayload = this.transformUserToBackend(userData)
      const response = await this.client.post<ApiResponse<BackendUser>>('/users', backendPayload)
      const backendUser = handleApiResponse(response)
      return this.transformUserFromBackend(backendUser)
    } catch (error: any) {
      console.warn('Create user API call failed:', error.message)
      throw error
    }
  }

  async updateUser(id: string, updates: any): Promise<any> {
    try {
      const backendPayload: UpdateUserPayload = {
        first_name: updates.firstName,
        last_name: updates.lastName,
        phone: updates.phone,
        user_type: updates.userType,
        role_ids: updates.roleIds,
        status: updates.status,
        profile: updates.profile,
        notifications: updates.notifications
      }

      // Remove undefined fields
      Object.keys(backendPayload).forEach(key => {
        if (backendPayload[key as keyof UpdateUserPayload] === undefined) {
          delete backendPayload[key as keyof UpdateUserPayload]
        }
      })

      const response = await this.client.patch<ApiResponse<BackendUser>>(`/users/${id}`, backendPayload)
      const backendUser = handleApiResponse(response)
      return this.transformUserFromBackend(backendUser)
    } catch (error: any) {
      console.warn('Update user API call failed:', error.message)
      throw error
    }
  }

  async deleteUser(id: string): Promise<void> {
    try {
      await this.client.delete(`/users/${id}`)
    } catch (error: any) {
      console.warn('Delete user API call failed:', error.message)
      throw error
    }
  }

  async bulkOperation(operation: any): Promise<{ success: string[], failed: string[] }> {
    try {
      const backendPayload: BulkUserOperation = {
        user_ids: operation.userIds,
        operation: operation.operation,
        role_id: operation.roleId
      }

      const response = await this.client.post<ApiResponse<{ success: string[], failed: string[] }>>(
        '/users/bulk',
        backendPayload
      )
      
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Bulk operation API call failed:', error.message)
      throw error
    }
  }

  async getRoles(): Promise<any[]> {
    try {
      const response = await this.client.get<ApiResponse<any>>('/roles')
      const backendData = handleApiResponse(response)

      // Backend returns { roles: [...] }
      const roles = backendData.roles || []

      return roles.map((role: BackendRole) => ({
        id: role.id,
        name: role.name,
        slug: role.slug,
        description: role.description,
        color: role.color,
        category: role.category,
        permissions: role.permissions,
        isSystemRole: role.is_system_role,
        tenantId: role.tenant_id,
        userCount: role.user_count,
        createdAt: role.created_at,
        updatedAt: role.updated_at
      }))
    } catch (error: any) {
      console.warn('Get roles API call failed:', error.message)
      throw error
    }
  }

  async exportUsers(format: string, filters?: any): Promise<void> {
    try {
      const queryParams = buildQueryParams({
        format,
        search: filters?.search,
        user_type: filters?.userType?.join(','),
        status: filters?.status?.join(','),
        roles: filters?.roles?.join(',')
      })

      const response = await this.client.get(`/users/export?${queryParams}`, {
        responseType: 'blob'
      })
      
      const blob = new Blob([response.data])
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = `users-export-${Date.now()}.${format}`
      document.body.appendChild(a)
      a.click()
      document.body.removeChild(a)
      URL.revokeObjectURL(url)
    } catch (error: any) {
      console.warn('Export users API call failed:', error.message)
      throw error
    }
  }

  async importUsers(file: File): Promise<any> {
    try {
      const formData = new FormData()
      formData.append('file', file)
      
      const response = await this.client.post<ApiResponse<any>>('/users/import', formData, {
        headers: {
          'Content-Type': 'multipart/form-data'
        }
      })
      
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Import users API call failed:', error.message)
      throw error
    }
  }

  // Session management
  async getUserSessions(userId: string): Promise<any[]> {
    try {
      const response = await this.client.get<ApiResponse<any[]>>(`/users/${userId}/sessions`)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get user sessions API call failed:', error.message)
      throw error
    }
  }

  async revokeSession(sessionId: string): Promise<void> {
    try {
      await this.client.delete(`/sessions/${sessionId}`)
    } catch (error: any) {
      console.warn('Revoke session API call failed:', error.message)
      throw error
    }
  }

  // Login history
  async getUserLoginHistory(userId: string): Promise<any[]> {
    try {
      const response = await this.client.get<ApiResponse<any[]>>(`/users/${userId}/login-history`)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get login history API call failed:', error.message)
      throw error
    }
  }
}

export const userManagementApi = new UserManagementApiService()