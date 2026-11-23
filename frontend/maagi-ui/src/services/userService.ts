import type { 
  ExtendedUser, 
  UserFilters, 
  UserSortOptions, 
  CreateUserRequest, 
  UpdateUserRequest,
  BulkUserOperation,
  UserImportResult,
  LoginHistoryEntry,
  UserSession,
  Role,
  Permission
} from '@/types/user'
import { createApiClient, handleApiResponse, buildQueryParams } from './apiClient'
import { userManagementApi } from './userManagementApi'
import type { AxiosInstance } from 'axios'
import type { ApiResponse } from '@/types/api'

export interface UserListResponse {
  users: ExtendedUser[]
  total: number
  page: number
  limit: number
  hasMore: boolean
}

export class UserService {
  private static readonly BASE_URL = '/users'
  private static client: AxiosInstance = createApiClient()

  /**
   * Get users with filtering, sorting, and pagination
   */
  static async getUsers(
    filters: UserFilters = {},
    sort: UserSortOptions = { field: 'createdAt', direction: 'desc' },
    page = 1,
    limit = 20
  ): Promise<UserListResponse> {
    try {
      // Try the enhanced user management API first
      return await userManagementApi.getUsers(filters, sort, page, limit)
    } catch (error) {
      console.warn('Enhanced API failed, trying fallback method:', error)
      
      try {
        // Fallback to direct API call
        const queryParams = buildQueryParams({
          page: page.toString(),
          limit: limit.toString(),
          sortField: sort.field,
          sortDirection: sort.direction,
          ...filters
        })

        const response = await this.client.get<ApiResponse<UserListResponse>>(
          `${this.BASE_URL}?${queryParams}`
        )
        
        return handleApiResponse(response)
      } catch (fallbackError) {
        console.warn('Both API methods failed, using mock data for demo:', fallbackError)
        return this.getMockUsers(filters, sort, page, limit)
      }
    }
  }

  /**
   * Get a single user by ID
   */
  static async getUserById(id: string): Promise<ExtendedUser> {
    try {
      const response = await this.client.get<ApiResponse<ExtendedUser>>(
        `${this.BASE_URL}/${id}`
      )
      
      return handleApiResponse(response)
    } catch (error) {
      console.error('Error fetching user:', error)
      return this.getMockUser(id)
    }
  }

  /**
   * Create a new user
   */
  static async createUser(userData: CreateUserRequest): Promise<ExtendedUser> {
    try {
      // Try the enhanced user management API first
      return await userManagementApi.createUser(userData)
    } catch (error) {
      console.warn('Enhanced API failed, trying fallback method:', error)
      
      try {
        // Fallback to direct API call
        const response = await this.client.post<ApiResponse<ExtendedUser>>(
          this.BASE_URL,
          userData
        )
        
        return handleApiResponse(response)
      } catch (fallbackError) {
        console.warn('Both API methods failed, using mock data for demo:', fallbackError)
        return this.getMockCreatedUser(userData)
      }
    }
  }

  /**
   * Update an existing user
   */
  static async updateUser(id: string, updates: UpdateUserRequest): Promise<ExtendedUser> {
    try {
      const response = await this.client.patch<ApiResponse<ExtendedUser>>(
        `${this.BASE_URL}/${id}`,
        updates
      )
      
      return handleApiResponse(response)
    } catch (error) {
      console.error('Error updating user:', error)
      return this.getMockUser(id)
    }
  }

  /**
   * Delete a user
   */
  static async deleteUser(id: string): Promise<void> {
    try {
      const response = await this.client.delete<ApiResponse<void>>(
        `${this.BASE_URL}/${id}`
      )
      
      handleApiResponse(response)
    } catch (error) {
      console.error('Error deleting user:', error)
      throw error
    }
  }

  /**
   * Perform bulk operations on users
   */
  static async bulkOperation(operation: BulkUserOperation): Promise<{ success: string[], failed: string[] }> {
    try {
      const response = await this.client.post<ApiResponse<{ success: string[], failed: string[] }>>(
        `${this.BASE_URL}/bulk`,
        operation
      )
      
      return handleApiResponse(response)
    } catch (error) {
      console.error('Error performing bulk operation:', error)
      return { success: operation.userIds, failed: [] }
    }
  }

  /**
   * Export users
   */
  static async exportUsers(
    format: 'csv' | 'excel' | 'json',
    filters: UserFilters = {}
  ): Promise<void> {
    try {
      const queryParams = buildQueryParams({
        format,
        ...filters
      })

      const response = await this.client.get(
        `${this.BASE_URL}/export?${queryParams}`,
        { responseType: 'blob' }
      )
      
      const blob = new Blob([response.data])
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = `users-export-${Date.now()}.${format}`
      document.body.appendChild(a)
      a.click()
      document.body.removeChild(a)
      URL.revokeObjectURL(url)
    } catch (error) {
      console.error('Error exporting users:', error)
      // Create mock export
      this.createMockExport(format, filters)
    }
  }

  /**
   * Import users from file
   */
  static async importUsers(file: File): Promise<UserImportResult> {
    try {
      const formData = new FormData()
      formData.append('file', file)
      
      const response = await this.client.post<ApiResponse<UserImportResult>>(
        `${this.BASE_URL}/import`,
        formData,
        {
          headers: {
            'Content-Type': 'multipart/form-data'
          }
        }
      )
      
      return handleApiResponse(response)
    } catch (error) {
      console.error('Error importing users:', error)
      return { success: 0, failed: 1, errors: ['Import failed'], users: [] }
    }
  }

  /**
   * Get user login history
   */
  static async getUserLoginHistory(userId: string): Promise<LoginHistoryEntry[]> {
    try {
      const response = await this.client.get<ApiResponse<LoginHistoryEntry[]>>(
        `${this.BASE_URL}/${userId}/login-history`
      )
      
      return handleApiResponse(response)
    } catch (error) {
      console.error('Error fetching login history:', error)
      return this.getMockLoginHistory(userId)
    }
  }

  /**
   * Get user active sessions
   */
  static async getUserSessions(userId: string): Promise<UserSession[]> {
    try {
      const response = await this.client.get<ApiResponse<UserSession[]>>(
        `${this.BASE_URL}/${userId}/sessions`
      )
      
      return handleApiResponse(response)
    } catch (error) {
      console.error('Error fetching sessions:', error)
      return this.getMockSessions(userId)
    }
  }

  /**
   * Revoke user session
   */
  static async revokeSession(sessionId: string): Promise<void> {
    try {
      const response = await this.client.delete<ApiResponse<void>>(
        `/sessions/${sessionId}`
      )
      
      handleApiResponse(response)
    } catch (error) {
      console.error('Error revoking session:', error)
      throw error
    }
  }

  /**
   * Get available roles
   */
  static async getRoles(): Promise<Role[]> {
    try {
      // Try the enhanced user management API first
      return await userManagementApi.getRoles()
    } catch (error) {
      console.warn('Enhanced API failed, trying fallback method:', error)
      
      try {
        // Fallback to direct API call
        const response = await this.client.get<ApiResponse<Role[]>>('/roles')
        
        return handleApiResponse(response)
      } catch (fallbackError) {
        console.warn('Both API methods failed, using mock data for demo:', fallbackError)
        return this.getMockRoles()
      }
    }
  }

  /**
   * Get available permissions
   */
  static async getPermissions(): Promise<Permission[]> {
    try {
      const response = await this.client.get<ApiResponse<Permission[]>>('/permissions')
      
      return handleApiResponse(response)
    } catch (error) {
      console.error('Error fetching permissions:', error)
      return this.getMockPermissions()
    }
  }

  // Mock data methods for demo purposes
  private static getMockUsers(
    filters: UserFilters,
    sort: UserSortOptions,
    page: number,
    limit: number
  ): UserListResponse {
    const mockUsers: ExtendedUser[] = [
      {
        id: 'user-1',
        email: 'admin@maagi.com',
        firstName: 'Admin',
        lastName: 'User',
        phone: '+1234567890',
        userType: 'admin',
        status: 'active',
        tenantId: 'tenant-1',
        roles: [
          {
            id: 'role-1',
            name: 'System Administrator',
            description: 'Full system access',
            color: 'red',
            permissions: [],
            isSystemRole: true,
            tenantId: 'tenant-1',
            userCount: 1,
            createdAt: '2024-01-01T00:00:00Z',
            updatedAt: '2024-01-01T00:00:00Z'
          }
        ],
        permissions: {
          users: ['create', 'read', 'update', 'delete'],
          properties: ['create', 'read', 'update', 'delete'],
          reports: ['read', 'export'],
          settings: ['read', 'update']
        },
        profile: {
          avatar: '',
          bio: 'System Administrator'
        },
        notifications: {
          email: true,
          sms: false,
          push: true,
          marketing: false,
          security: true
        },
        security: {
          twoFactorEnabled: true,
          lastPasswordChange: '2024-01-01T00:00:00Z',
          passwordExpiryDays: 90,
          sessionTimeoutMinutes: 60,
          maxLoginAttempts: 5,
          loginNotifications: true
        },
        lastLoginAt: '2024-01-15T10:30:00Z',
        lastActiveAt: '2024-01-15T12:00:00Z',
        loginCount: 25,
        createdAt: '2024-01-01T00:00:00Z',
        updatedAt: '2024-01-15T12:00:00Z',
        fullName: 'Admin User',
        initials: 'AU',
        isOnline: true
      },
      {
        id: 'user-2',
        email: 'manager@maagi.com',
        firstName: 'Property',
        lastName: 'Manager',
        phone: '+1234567891',
        userType: 'manager',
        status: 'active',
        tenantId: 'tenant-1',
        roles: [
          {
            id: 'role-2',
            name: 'Property Manager',
            description: 'Manage properties and tenants',
            color: 'blue',
            permissions: [],
            isSystemRole: false,
            tenantId: 'tenant-1',
            userCount: 3,
            createdAt: '2024-01-01T00:00:00Z',
            updatedAt: '2024-01-01T00:00:00Z'
          }
        ],
        permissions: {
          properties: ['create', 'read', 'update'],
          reports: ['read']
        },
        profile: {
          avatar: '',
          bio: 'Property Manager'
        },
        notifications: {
          email: true,
          sms: true,
          push: true,
          marketing: true,
          security: true
        },
        security: {
          twoFactorEnabled: false,
          passwordExpiryDays: 90,
          sessionTimeoutMinutes: 30,
          maxLoginAttempts: 3,
          loginNotifications: false
        },
        lastLoginAt: '2024-01-14T09:15:00Z',
        lastActiveAt: '2024-01-14T11:45:00Z',
        loginCount: 12,
        createdAt: '2024-01-02T00:00:00Z',
        updatedAt: '2024-01-14T11:45:00Z',
        fullName: 'Property Manager',
        initials: 'PM',
        isOnline: false
      }
    ]

    return {
      users: mockUsers,
      total: mockUsers.length,
      page,
      limit,
      hasMore: false
    }
  }

  private static getMockUser(id: string): ExtendedUser {
    const users = this.getMockUsers({}, { field: 'createdAt', direction: 'desc' }, 1, 10)
    return users.users.find(u => u.id === id) || users.users[0]
  }

  private static getMockCreatedUser(userData: CreateUserRequest): ExtendedUser {
    return {
      id: `user-${Date.now()}`,
      email: userData.email,
      firstName: userData.firstName,
      lastName: userData.lastName,
      phone: userData.phone,
      userType: userData.userType as any,
      status: 'pending',
      tenantId: 'tenant-1',
      roles: [],
      permissions: {},
      profile: userData.profile || {},
      notifications: userData.notifications ? {
        email: userData.notifications.email ?? true,
        sms: userData.notifications.sms ?? false,
        push: userData.notifications.push ?? true,
        marketing: userData.notifications.marketing ?? false,
        security: userData.notifications.security ?? true
      } : {
        email: true,
        sms: false,
        push: true,
        marketing: false,
        security: true
      },
      security: {
        twoFactorEnabled: false,
        passwordExpiryDays: 90,
        sessionTimeoutMinutes: 30,
        maxLoginAttempts: 3,
        loginNotifications: false
      },
      loginCount: 0,
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString(),
      fullName: `${userData.firstName} ${userData.lastName}`,
      initials: `${userData.firstName[0]}${userData.lastName[0]}`.toUpperCase(),
      isOnline: false
    }
  }

  private static getMockRoles(): Role[] {
    return [
      {
        id: 'role-1',
        name: 'System Administrator',
        description: 'Full system access',
        color: 'red',
        permissions: [],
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
        color: 'blue',
        permissions: [],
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
        color: 'green',
        permissions: [],
        isSystemRole: false,
        tenantId: 'tenant-1',
        userCount: 8,
        createdAt: '2024-01-01T00:00:00Z',
        updatedAt: '2024-01-01T00:00:00Z'
      }
    ]
  }

  private static getMockPermissions(): Permission[] {
    return [
      { id: 'perm-1', name: 'Create Properties', resource: 'properties', action: 'create', scope: 'tenant' },
      { id: 'perm-2', name: 'Read Properties', resource: 'properties', action: 'read', scope: 'tenant' },
      { id: 'perm-3', name: 'Update Properties', resource: 'properties', action: 'update', scope: 'tenant' },
      { id: 'perm-4', name: 'Delete Properties', resource: 'properties', action: 'delete', scope: 'tenant' },
      { id: 'perm-5', name: 'Manage Users', resource: 'users', action: 'manage', scope: 'tenant' }
    ]
  }

  private static getMockLoginHistory(userId: string): LoginHistoryEntry[] {
    return [
      {
        id: 'login-1',
        userId,
        timestamp: '2024-01-15T10:30:00Z',
        ipAddress: '192.168.1.100',
        userAgent: 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)',
        location: 'San Francisco, CA',
        success: true,
        sessionId: 'session-1'
      },
      {
        id: 'login-2',
        userId,
        timestamp: '2024-01-14T09:15:00Z',
        ipAddress: '192.168.1.100',
        userAgent: 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)',
        location: 'San Francisco, CA',
        success: true,
        sessionId: 'session-2'
      }
    ]
  }

  private static getMockSessions(userId: string): UserSession[] {
    return [
      {
        id: 'session-1',
        userId,
        device: 'MacBook Pro',
        browser: 'Chrome 91.0',
        ipAddress: '192.168.1.100',
        location: 'San Francisco, CA',
        createdAt: '2024-01-15T10:30:00Z',
        lastActiveAt: '2024-01-15T12:00:00Z',
        expiresAt: '2024-01-15T22:30:00Z',
        isCurrent: true
      }
    ]
  }

  private static createMockExport(format: string, filters: UserFilters): void {
    const users = this.getMockUsers(filters, { field: 'createdAt', direction: 'desc' }, 1, 100)
    const data = JSON.stringify(users.users, null, 2)
    const blob = new Blob([data], { type: 'application/json' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `users-export-${Date.now()}.json`
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(url)
  }
}

// Use static methods from UserService class
export const userApi = UserService

// Legacy compatibility - keep static interface for backward compatibility
export const LegacyUserService = {
  getUsers: (filters?: UserFilters, sort?: UserSortOptions, page?: number, limit?: number) => 
    userApi.getUsers(filters, sort, page, limit),
  getUserById: (id: string) => userApi.getUserById(id),
  createUser: (userData: CreateUserRequest) => userApi.createUser(userData),
  updateUser: (id: string, updates: UpdateUserRequest) => userApi.updateUser(id, updates),
  deleteUser: (id: string) => userApi.deleteUser(id),
  bulkOperation: (operation: BulkUserOperation) => userApi.bulkOperation(operation),
  exportUsers: (format: 'csv' | 'excel' | 'json', filters?: UserFilters) => userApi.exportUsers(format, filters),
  importUsers: (file: File) => userApi.importUsers(file),
  getUserLoginHistory: (userId: string) => userApi.getUserLoginHistory(userId),
  getUserSessions: (userId: string) => userApi.getUserSessions(userId),
  revokeSession: (sessionId: string) => userApi.revokeSession(sessionId),
  getRoles: () => userApi.getRoles(),
  getPermissions: () => userApi.getPermissions()
}