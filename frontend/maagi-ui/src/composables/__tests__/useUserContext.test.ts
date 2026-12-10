/**
 * Unit Tests for useUserContext Composable
 */

import { describe, it, expect, beforeEach, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { useUserContext } from '../useUserContext'
import { useAuthStore } from '@/stores/auth'
import type { User } from '@/types/auth'
import { RoleCategory, UIProfile } from '@/types/roles'

// Mock the auth store
vi.mock('@/stores/auth', () => ({
  useAuthStore: vi.fn()
}))

describe('useUserContext', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  describe('Guest User Context', () => {
    it('should return guest context when no user is authenticated', () => {
      const mockAuthStore = {
        user: null,
        isAuthenticated: false
      }
      vi.mocked(useAuthStore).mockReturnValue(mockAuthStore as any)

      const { userContext, isAuthenticated, isAgencyUser, isExternalUser } = useUserContext()

      expect(userContext.value.user.firstName).toBe('Guest')
      expect(userContext.value.primaryRole.slug).toBe('guest')
      expect(userContext.value.primaryRole.category).toBe(RoleCategory.EXTERNAL)
      expect(userContext.value.primaryRole.uiProfile).toBe(UIProfile.RENTER_PORTAL)
      expect(isAuthenticated.value).toBe(false)
      expect(isAgencyUser.value).toBe(false)
      expect(isExternalUser.value).toBe(true)
    })

    it('should create proper guest organization context', () => {
      const mockAuthStore = {
        user: null,
        isAuthenticated: false
      }
      vi.mocked(useAuthStore).mockReturnValue(mockAuthStore as any)

      const { userContext } = useUserContext()

      expect(userContext.value.organizationContext.organizationType).toBe('individual_owner')
      expect(userContext.value.organizationContext.organizationId).toBe('')
      expect(userContext.value.experienceLevel).toBe('beginner')
      expect(userContext.value.preferredWorkflow).toBe('guided')
    })
  })

  describe('Legacy User Conversion', () => {
    it('should convert legacy system admin user correctly', () => {
      const legacyUser: User = {
        id: 'user-1',
        email: 'admin@test.com',
        firstName: 'System',
        lastName: 'Admin',
        userType: 'system_admin',
        status: 'active',
        tenantId: 'org-1',
        preferredLanguage: 'en',
        roles: [],
        permissions: {
          users: ['create', 'read', 'update', 'delete'],
          system: ['admin']
        }
      }

      const mockAuthStore = {
        user: legacyUser,
        isAuthenticated: true
      }
      vi.mocked(useAuthStore).mockReturnValue(mockAuthStore as any)

      const { userContext, isAuthenticated, isAgencyUser } = useUserContext()

      expect(userContext.value.user.primaryRole.slug).toBe('system_admin')
      expect(userContext.value.user.primaryRole.name).toBe('System Admin')
      expect(userContext.value.organizationContext.organizationType).toBe('agency')
      expect(isAuthenticated.value).toBe(true)
      expect(isAgencyUser.value).toBe(true)
    })

    it('should convert legacy property owner user correctly', () => {
      const legacyUser: User = {
        id: 'user-2',
        email: 'owner@test.com',
        firstName: 'Property',
        lastName: 'Owner',
        userType: 'owner',
        status: 'active',
        tenantId: 'agency-1',
        preferredLanguage: 'fr',
        roles: [],
        permissions: {
          properties: ['read']
        }
      }

      const mockAuthStore = {
        user: legacyUser,
        isAuthenticated: true
      }
      vi.mocked(useAuthStore).mockReturnValue(mockAuthStore as any)

      const { userContext, uiProfile, organizationType } = useUserContext()

      expect(userContext.value.user.primaryRole.slug).toBe('owner')
      expect(userContext.value.user.primaryRole.uiProfile).toBe(UIProfile.OWNER_PORTAL)
      expect(organizationType.value).toBe('individual_owner')
      expect(uiProfile.value).toBe(UIProfile.OWNER_PORTAL)
      expect(userContext.value.organizationContext.managingAgencyId).toBe('agency-1')
    })

    it('should convert legacy tenant user correctly', () => {
      const legacyUser: User = {
        id: 'user-3',
        email: 'tenant@test.com',
        firstName: 'Test',
        lastName: 'Tenant',
        userType: 'renter',
        status: 'active',
        tenantId: 'agency-1',
        preferredLanguage: 'en',
        roles: [],
        permissions: {}
      }

      const mockAuthStore = {
        user: legacyUser,
        isAuthenticated: true
      }
      vi.mocked(useAuthStore).mockReturnValue(mockAuthStore as any)

      const { userContext, isExternalUser, uiProfile } = useUserContext()

      expect(userContext.value.user.primaryRole.slug).toBe('renter')
      expect(userContext.value.user.primaryRole.uiProfile).toBe(UIProfile.RENTER_PORTAL)
      expect(isExternalUser.value).toBe(true)
      expect(uiProfile.value).toBe(UIProfile.RENTER_PORTAL)
      expect(userContext.value.organizationContext.organizationType).toBe('individual_owner')
    })
  })

  describe('Enhanced User Handling', () => {
    it('should handle enhanced user with role hierarchy', () => {
      const enhancedUser = {
        id: 'user-4',
        email: 'manager@test.com',
        firstName: 'Property',
        lastName: 'Manager',
        status: 'active',
        tenantId: 'agency-1',
        preferredLanguage: 'en',
        roles: [{
          id: 'role-1',
          name: 'Property Manager',
          slug: 'property_manager',
          category: RoleCategory.AGENCY,
          uiProfile: UIProfile.PROPERTY_DASHBOARD,
          organizationLevel: 2,
          permissions: [
            {
              id: 'perm-1',
              name: 'Create Properties',
              slug: 'properties:create',
              resource: 'properties',
              action: 'create',
              scope: 'organization'
            }
          ],
          isSystemRole: false,
          metadata: { department: 'property_management' },
          createdAt: new Date().toISOString(),
          updatedAt: new Date().toISOString()
        }],
        primaryRole: {
          id: 'role-1',
          name: 'Property Manager',
          slug: 'property_manager',
          category: RoleCategory.AGENCY,
          uiProfile: UIProfile.PROPERTY_DASHBOARD,
          organizationLevel: 2,
          permissions: [],
          isSystemRole: false,
          metadata: {},
          createdAt: new Date().toISOString(),
          updatedAt: new Date().toISOString()
        },
        effectivePermissions: {
          properties: ['create', 'read', 'update']
        },
        organizationContext: {
          organizationId: 'agency-1',
          organizationName: 'Test Agency',
          organizationType: 'agency'
        },
        userPreferences: {
          language: 'en',
          workflowType: 'express',
          experienceLevel: 'expert',
          layoutDensity: 'comfortable',
          navigationStyle: 'sidebar',
          enableQuickActions: true,
          mobileOptimizations: false
        },
        fullName: 'Property Manager',
        initials: 'PM',
        isOnline: true
      }

      const mockAuthStore = {
        user: enhancedUser,
        isAuthenticated: true
      }
      vi.mocked(useAuthStore).mockReturnValue(mockAuthStore as any)

      const { userContext, isAgencyUser, experienceLevel, preferredWorkflow } = useUserContext()

      expect(userContext.value.user.primaryRole.slug).toBe('property_manager')
      expect(userContext.value.user.primaryRole.category).toBe(RoleCategory.AGENCY)
      expect(isAgencyUser.value).toBe(true)
      expect(experienceLevel.value).toBe('expert')
      expect(preferredWorkflow.value).toBe('express')
      expect(userContext.value.organizationContext.organizationType).toBe('agency')
    })
  })

  describe('Device Detection', () => {
    it('should detect mobile device', () => {
      // Mock window.innerWidth for mobile
      Object.defineProperty(window, 'innerWidth', {
        writable: true,
        configurable: true,
        value: 500
      })

      // Mock navigator.userAgent for mobile
      Object.defineProperty(navigator, 'userAgent', {
        writable: true,
        configurable: true,
        value: 'Mozilla/5.0 (iPhone; CPU iPhone OS 14_7_1 like Mac OS X)'
      })

      const mockAuthStore = {
        user: null,
        isAuthenticated: false
      }
      vi.mocked(useAuthStore).mockReturnValue(mockAuthStore as any)

      const { deviceType, isMobile, isDesktop } = useUserContext()

      expect(deviceType.value).toBe('mobile')
      expect(isMobile.value).toBe(true)
      expect(isDesktop.value).toBe(false)
    })

    it('should detect desktop device', () => {
      // Mock window.innerWidth for desktop
      Object.defineProperty(window, 'innerWidth', {
        writable: true,
        configurable: true,
        value: 1200
      })

      // Mock navigator.userAgent for desktop
      Object.defineProperty(navigator, 'userAgent', {
        writable: true,
        configurable: true,
        value: 'Mozilla/5.0 (Windows NT 10.0; Win64; x64)'
      })

      const mockAuthStore = {
        user: null,
        isAuthenticated: false
      }
      vi.mocked(useAuthStore).mockReturnValue(mockAuthStore as any)

      const { deviceType, isDesktop, isMobile } = useUserContext()

      expect(deviceType.value).toBe('desktop')
      expect(isDesktop.value).toBe(true)
      expect(isMobile.value).toBe(false)
    })
  })

  describe('Organization Context', () => {
    it('should correctly identify agency users', () => {
      const agencyUser: User = {
        id: 'user-5',
        email: 'admin@agency.com',
        firstName: 'Agency',
        lastName: 'Admin',
        userType: 'agency_admin',
        status: 'active',
        tenantId: 'agency-1',
        preferredLanguage: 'en',
        roles: [],
        permissions: {}
      }

      const mockAuthStore = {
        user: agencyUser,
        isAuthenticated: true
      }
      vi.mocked(useAuthStore).mockReturnValue(mockAuthStore as any)

      const { userContext, organizationType } = useUserContext()

      expect(organizationType.value).toBe('agency')
      expect(userContext.value.organizationContext.organizationType).toBe('agency')
      expect(userContext.value.organizationContext.organizationId).toBe('agency-1')
    })

    it('should correctly identify external users with managing agency', () => {
      const externalUser: User = {
        id: 'user-6',
        email: 'owner@example.com',
        firstName: 'Property',
        lastName: 'Owner',
        userType: 'owner',
        status: 'active',
        tenantId: 'agency-1', // This is the managing agency for external users
        preferredLanguage: 'en',
        roles: [],
        permissions: {}
      }

      const mockAuthStore = {
        user: externalUser,
        isAuthenticated: true
      }
      vi.mocked(useAuthStore).mockReturnValue(mockAuthStore as any)

      const { userContext, organizationType } = useUserContext()

      expect(organizationType.value).toBe('individual_owner')
      expect(userContext.value.organizationContext.organizationType).toBe('individual_owner')
      expect(userContext.value.organizationContext.managingAgencyId).toBe('agency-1')
      expect(userContext.value.organizationContext.clientType).toBe('property_owner')
    })
  })

  describe('User Preferences', () => {
    it('should provide default preferences for users without preferences', () => {
      const userWithoutPrefs: User = {
        id: 'user-7',
        email: 'test@example.com',
        firstName: 'Test',
        lastName: 'User',
        userType: 'renter',
        status: 'active',
        tenantId: 'agency-1',
        preferredLanguage: 'fr',
        roles: [],
        permissions: {}
      }

      const mockAuthStore = {
        user: userWithoutPrefs,
        isAuthenticated: true
      }
      vi.mocked(useAuthStore).mockReturnValue(mockAuthStore as any)

      const { userPreferences, experienceLevel, preferredWorkflow } = useUserContext()

      expect(userPreferences.value.language).toBe('en') // Default language
      expect(userPreferences.value.workflowType).toBe('guided')
      expect(userPreferences.value.experienceLevel).toBe('beginner')
      expect(experienceLevel.value).toBe('beginner')
      expect(preferredWorkflow.value).toBe('guided')
    })
  })

  describe('Computed Properties', () => {
    it('should provide correct computed user information', () => {
      const testUser: User = {
        id: 'user-8',
        email: 'test@example.com',
        firstName: 'John',
        lastName: 'Doe',
        userType: 'property_manager',
        status: 'active',
        tenantId: 'agency-1',
        preferredLanguage: 'en',
        roles: [],
        permissions: {}
      }

      const mockAuthStore = {
        user: testUser,
        isAuthenticated: true
      }
      vi.mocked(useAuthStore).mockReturnValue(mockAuthStore as any)

      const { userContext } = useUserContext()

      expect(userContext.value.user.fullName).toBe('John Doe')
      expect(userContext.value.user.initials).toBe('JD')
      expect(userContext.value.user.isOnline).toBe(true)
    })
  })
})