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

const { mockAxiosInstance } = vi.hoisted(() => ({
  mockAxiosInstance: {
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
}))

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

const sessionUser = {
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
} as unknown as User

// Unsigned JWT-shaped token with the given expiry (seconds since epoch)
const tokenExpiringAt = (expSeconds: number) =>
  `h.${btoa(JSON.stringify({ exp: expSeconds }))}.s`
const validToken = () => tokenExpiringAt(Math.floor(Date.now() / 1000) + 3600)
const expiredToken = () => tokenExpiringAt(Math.floor(Date.now() / 1000) - 3600)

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

    // The service is a singleton holding session state; most methods
    // require an active session (ensureValidToken).
    authApi.updateSession(sessionUser, validToken(), 'refresh-token')
    vi.mocked(localStorage.setItem).mockClear()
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
      
      expect(mockAxiosInstance.post).toHaveBeenCalledWith(
        '/auth/login',
        credentials,
        expect.objectContaining({ skipAuth: true, skipAuthRedirect: true })
      )
      expect(result.accessToken).toBe('mock-access-token')
      expect(result.refreshToken).toBe('mock-refresh-token')
      expect(result.user.email).toBe('test@example.com')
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
      expect(result.accessToken).toBe('mock-access-token')
      expect(result.user.email).toBe('new@example.com')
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
      
      expect(mockAxiosInstance.post).toHaveBeenCalledWith(
        '/auth/logout',
        { refresh_token: 'refresh-token' },
        expect.objectContaining({ timeout: 3000, skipAuthRedirect: true })
      )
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

    it('should return the cached session user without calling the API', async () => {
      const result = await authApi.getCurrentUser()

      expect(mockAxiosInstance.get).not.toHaveBeenCalled()
      expect(result.id).toBe(mockUser.id)
    })

    it('should throw when there is no active session', async () => {
      authApi.clearAuthToken()

      await expect(authApi.getCurrentUser()).rejects.toThrow('No active session')
      expect(mockAxiosInstance.get).not.toHaveBeenCalled()
    })
  })

  describe('refreshToken', () => {
    it('should return the current token when it is still valid', async () => {
      const token = validToken()
      authApi.updateSession(sessionUser, token, 'refresh-token')

      const result = await authApi.refreshToken()

      expect(mockAxiosInstance.post).not.toHaveBeenCalled()
      expect(result.accessToken).toBe(token)
    })

    it('should refresh an expired token using the snake_case backend response', async () => {
      authApi.updateSession(sessionUser, expiredToken(), 'old-refresh-token')
      mockAxiosInstance.post.mockResolvedValue({
        data: {
          data: { access_token: 'new-access-token', refresh_token: 'new-refresh-token' }
        }
      })

      const result = await authApi.refreshToken()

      expect(mockAxiosInstance.post).toHaveBeenCalledWith('/auth/refresh', {
        refresh_token: 'old-refresh-token'
      })
      expect(result.accessToken).toBe('new-access-token')
      expect(result.refreshToken).toBe('new-refresh-token')
    })
  })

  describe('hasPermission', () => {
    beforeEach(() => {
      // Mock session with permissions
      authApi.updateSession({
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
        } as unknown as User, validToken())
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
      authApi.updateSession({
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
        } as unknown as User, validToken())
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
      authApi.updateSession(sessionUser, validToken())

      const result = authApi.isAuthenticated()
      expect(result).toBe(true)
    })

    it('should return false when no session', () => {
      authApi.clearAuthToken()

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