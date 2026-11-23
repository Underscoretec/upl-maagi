/**
 * Unit tests for Auth API service
 */

import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { authApi } from '@/services/authApi'
import type { 
  LoginCredentials, 
  LoginResponse, 
  RegisterRequest,
  User,
  UserSession 
} from '@/types/auth'

// Mock the createApiClient
vi.mock('@/services/apiClient', () => ({
  createApiClient: vi.fn(() => mockAxiosInstance),
  MAAGIApiError: class MAAGIApiError extends Error {
    constructor(error: any) {
      super(error.message)
      this.name = 'MAAGIApiError'
    }
  }
}))

const mockAxiosInstance = {
  post: vi.fn(),
  get: vi.fn(),
  put: vi.fn(),
  delete: vi.fn(),
  defaults: {
    headers: {
      common: {}
    }
  }
}

describe('AuthApi Service', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    
    // Mock localStorage
    Object.defineProperty(window, 'localStorage', {
      value: {
        getItem: vi.fn(),
        setItem: vi.fn(),
        removeItem: vi.fn(),
        clear: vi.fn()
      },
      writable: true
    })
    
    // Mock console methods
    vi.spyOn(console, 'log').mockImplementation(() => {})
    vi.spyOn(console, 'warn').mockImplementation(() => {})
    vi.spyOn(console, 'error').mockImplementation(() => {})
  })

  afterEach(() => {
    vi.restoreAllMocks()
  })

  describe('login', () => {
    const credentials: LoginCredentials = {
      email: 'test@example.com',
      password: 'password123'
    }

    const mockLoginResponse: LoginResponse = {
      accessToken: 'mock-access-token',
      refreshToken: 'mock-refresh-token',
      user: {
        id: 'user-1',
        email: 'test@example.com',
        firstName: 'John',
        lastName: 'Doe',
        userType: 'admin',
        status: 'active',
        tenantId: 'tenant-1',
        preferredLanguage: 'en',
        roles: [],
        permissions: {}
      },
      expiresIn: 3600
    }

    it('should login successfully', async () => {
      mockAxiosInstance.post.mockResolvedValue({
        data: { data: mockLoginResponse }
      })
      
      const result = await authApi.login(credentials)
      
      expect(mockAxiosInstance.post).toHaveBeenCalledWith('/auth/login', credentials)
      expect(result).toEqual(mockLoginResponse)
      expect(localStorage.setItem).toHaveBeenCalledWith('maagi_access_token', 'mock-access-token')
      expect(localStorage.setItem).toHaveBeenCalledWith('maagi_refresh_token', 'mock-refresh-token')
    })

    it('should handle login failure', async () => {
      const error = new Error('Invalid credentials')
      mockAxiosInstance.post.mockRejectedValue(error)
      
      await expect(authApi.login(credentials)).rejects.toThrow('Invalid credentials')
    })
  })

  describe('register', () => {
    const registerData: RegisterRequest = {
      email: 'new@example.com',
      password: 'password123',
      firstName: 'Jane',
      lastName: 'Doe',
      userType: 'manager'
    }

    const mockRegisterResponse: LoginResponse = {
      accessToken: 'mock-access-token',
      user: {
        id: 'user-2',
        email: 'new@example.com',
        firstName: 'Jane',
        lastName: 'Doe',
        userType: 'manager',
        status: 'active',
        tenantId: 'tenant-1',
        preferredLanguage: 'en',
        roles: [],
        permissions: {}
      }
    }

    it('should register successfully', async () => {
      mockAxiosInstance.post.mockResolvedValue({
        data: { data: mockRegisterResponse }
      })
      
      const result = await authApi.register(registerData)
      
      expect(mockAxiosInstance.post).toHaveBeenCalledWith('/auth/register', registerData)
      expect(result).toEqual(mockRegisterResponse)
    })

    it('should handle registration failure', async () => {
      const error = new Error('Email already exists')
      mockAxiosInstance.post.mockRejectedValue(error)
      
      await expect(authApi.register(registerData)).rejects.toThrow('Email already exists')
    })
  })

  describe('logout', () => {
    it('should logout successfully', async () => {
      mockAxiosInstance.post.mockResolvedValue({ data: { success: true } })
      
      await authApi.logout()
      
      expect(mockAxiosInstance.post).toHaveBeenCalledWith('/auth/logout', expect.any(Object))
      expect(localStorage.removeItem).toHaveBeenCalledWith('maagi_access_token')
      expect(localStorage.removeItem).toHaveBeenCalledWith('maagi_refresh_token')
    })

    it('should clear session even if logout request fails', async () => {
      mockAxiosInstance.post.mockRejectedValue(new Error('Network error'))
      
      await authApi.logout()
      
      expect(localStorage.removeItem).toHaveBeenCalledWith('maagi_access_token')
      expect(localStorage.removeItem).toHaveBeenCalledWith('maagi_refresh_token')
    })
  })

  describe('getCurrentUser', () => {
    const mockUser: User = {
      id: 'user-1',
      email: 'test@example.com',
      firstName: 'John',
      lastName: 'Doe',
      userType: 'admin',
      status: 'active',
      tenantId: 'tenant-1',
      preferredLanguage: 'en',
      roles: [],
      permissions: {}
    }

    it('should get current user successfully', async () => {
      mockAxiosInstance.get.mockResolvedValue({
        data: { data: mockUser }
      })

      const result = await authApi.getCurrentUser()

      expect(mockAxiosInstance.get).toHaveBeenCalledWith('/users/profile')
      expect(result).toEqual(mockUser)
    })

    it('should throw when API fails and no cached user', async () => {
      mockAxiosInstance.get.mockRejectedValue(new Error('Network error'))

      await expect(authApi.getCurrentUser()).rejects.toThrow('Network error')
    })
  })

  describe('refreshToken', () => {
    it('should refresh token successfully', async () => {
      const mockResponse = {
        accessToken: 'new-access-token',
        refreshToken: 'new-refresh-token'
      }
      
      // Mock session data
      vi.spyOn(authApi, 'getSession').mockReturnValue({
        user: {} as User,
        accessToken: 'old-token',
        refreshToken: 'old-refresh-token',
        expiresAt: Date.now() + 1000000,
        lastActivity: Date.now()
      })
      
      mockAxiosInstance.post.mockResolvedValue({
        data: { data: mockResponse }
      })
      
      const result = await authApi.refreshToken()
      
      expect(result.accessToken).toBe('new-access-token')
    })
  })

  describe('hasPermission', () => {
    beforeEach(() => {
      // Mock session with permissions
      vi.spyOn(authApi, 'getSession').mockReturnValue({
        user: {
          id: 'test-user',
          email: 'test@example.com',
          firstName: 'Test',
          lastName: 'User',
          phone: '1234567890',
          status: 'active',
          userType: 'admin',
          tenantId: 'tenant-1',
          preferredLanguage: 'en',
          permissions: {
            users: ['read', 'create', 'update'],
            properties: ['read']
          },
          roles: []
        },
        accessToken: 'token',
        expiresAt: Date.now() + 1000000,
        lastActivity: Date.now()
      })
    })

    it('should return true for valid permission', () => {
      const result = authApi.hasPermission('users', 'read')
      expect(result).toBe(true)
    })

    it('should return false for invalid permission', () => {
      const result = authApi.hasPermission('users', 'delete')
      expect(result).toBe(false)
    })

    it('should return false for invalid resource', () => {
      const result = authApi.hasPermission('invalid', 'read')
      expect(result).toBe(false)
    })
  })

  describe('hasRole', () => {
    beforeEach(() => {
      // Mock session with roles
      vi.spyOn(authApi, 'getSession').mockReturnValue({
        user: {
          id: 'test-user',
          email: 'test@example.com',
          firstName: 'Test',
          lastName: 'User',
          phone: '1234567890',
          status: 'active',
          userType: 'admin',
          tenantId: 'tenant-1',
          preferredLanguage: 'en',
          permissions: {},
          roles: [
            { id: '1', name: 'Admin', description: 'Admin role', permissions: [] },
            { id: '2', name: 'Manager', description: 'Manager role', permissions: [] }
          ]
        },
        accessToken: 'token',
        expiresAt: Date.now() + 1000000,
        lastActivity: Date.now()
      })
    })

    it('should return true for valid role', () => {
      const result = authApi.hasRole('Admin')
      expect(result).toBe(true)
    })

    it('should return false for invalid role', () => {
      const result = authApi.hasRole('SuperAdmin')
      expect(result).toBe(false)
    })

    it('should return true if user has any of the specified roles', () => {
      const result = authApi.hasRole('SuperAdmin', 'Manager')
      expect(result).toBe(true)
    })
  })

  describe('isAuthenticated', () => {
    it('should return true when session is valid', () => {
      vi.spyOn(authApi, 'getSession').mockReturnValue({
        user: {} as User,
        accessToken: 'valid-token',
        expiresAt: Date.now() + 1000000,
        lastActivity: Date.now()
      })
      
      const result = authApi.isAuthenticated()
      expect(result).toBe(true)
    })

    it('should return false when no session', () => {
      vi.spyOn(authApi, 'getSession').mockReturnValue(null)
      
      const result = authApi.isAuthenticated()
      expect(result).toBe(false)
    })
  })

  describe('changePassword', () => {
    it('should change password successfully', async () => {
      mockAxiosInstance.post.mockResolvedValue({ data: { success: true } })
      
      await authApi.changePassword('oldpass', 'newpass')
      
      expect(mockAxiosInstance.post).toHaveBeenCalledWith('/auth/change-password', {
        currentPassword: 'oldpass',
        newPassword: 'newpass'
      })
    })

    it('should handle password change failure', async () => {
      const error = new Error('Current password incorrect')
      mockAxiosInstance.post.mockRejectedValue(error)
      
      await expect(authApi.changePassword('wrong', 'newpass')).rejects.toThrow('Current password incorrect')
    })
  })

  describe('getUserSessions', () => {
    const mockSessions: UserSession[] = [
      {
        id: 'session-1',
        userId: 'user-1',
        deviceInfo: 'Chrome on Windows',
        ipAddress: '192.168.1.1',
        lastActivity: '2025-01-01T10:00:00Z',
        createdAt: '2025-01-01T08:00:00Z',
        isCurrent: true
      }
    ]

    it('should get user sessions successfully', async () => {
      mockAxiosInstance.get.mockResolvedValue({
        data: { data: mockSessions }
      })
      
      const result = await authApi.getUserSessions()
      
      expect(mockAxiosInstance.get).toHaveBeenCalledWith('/auth/sessions')
      expect(result).toEqual(mockSessions)
    })
  })

  describe('revokeSession', () => {
    it('should revoke session successfully', async () => {
      mockAxiosInstance.delete.mockResolvedValue({ data: { success: true } })
      
      await authApi.revokeSession('session-123')
      
      expect(mockAxiosInstance.delete).toHaveBeenCalledWith('/auth/sessions/session-123')
    })
  })

  describe('checkAuthorization', () => {
    it('should return true for authorized action', async () => {
      mockAxiosInstance.post.mockResolvedValue({
        data: { data: { authorized: true } }
      })
      
      const result = await authApi.checkAuthorization('users', 'create')
      
      expect(mockAxiosInstance.post).toHaveBeenCalledWith('/auth/check', {
        resource: 'users',
        action: 'create'
      })
      expect(result).toBe(true)
    })

    it('should return false for unauthorized action', async () => {
      mockAxiosInstance.post.mockResolvedValue({
        data: { data: { authorized: false } }
      })
      
      const result = await authApi.checkAuthorization('admin', 'delete')
      
      expect(result).toBe(false)
    })

    it('should return false on error', async () => {
      mockAxiosInstance.post.mockRejectedValue(new Error('Network error'))
      
      const result = await authApi.checkAuthorization('users', 'create')
      
      expect(result).toBe(false)
    })
  })
})