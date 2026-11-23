/**
 * Unit Tests for useRolePermissions Composable
 */

import { describe, it, expect, beforeEach, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { useRolePermissions } from '../useRolePermissions'
import { useUserContext } from '../useUserContext'
import type { UnifiedRole, Permission, PermissionContext, UserContext } from '@/types/roles'
import { RoleCategory, UIProfile, PermissionScope } from '@/types/roles'

// Mock the user context
vi.mock('../useUserContext', () => ({
  useUserContext: vi.fn()
}))

describe('useRolePermissions', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  describe('Basic Permission Checking', () => {
    it('should correctly identify permissions from direct roles', () => {
      const mockRole: UnifiedRole = {
        id: 'role-1',
        name: 'Property Manager',
        slug: 'property_manager',
        description: 'Manages properties',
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
            scope: PermissionScope.ORGANIZATION
          },
          {
            id: 'perm-2',
            name: 'Read Properties',
            slug: 'properties:read',
            resource: 'properties',
            action: 'read',
            scope: PermissionScope.ORGANIZATION
          }
        ],
        isSystemRole: false,
        metadata: {},
        createdAt: new Date().toISOString(),
        updatedAt: new Date().toISOString()
      }

      const mockUserContext: UserContext = {
        user: {} as any,
        primaryRole: mockRole,
        allRoles: [mockRole],
        effectivePermissions: {
          properties: ['create', 'read']
        },
        organizationContext: {} as any,
        userPreferences: {} as any,
        experienceLevel: 'intermediate',
        preferredWorkflow: 'standard',
        deviceType: 'desktop'
      }

      vi.mocked(useUserContext).mockReturnValue({
        userContext: { value: mockUserContext }
      } as any)

      const { hasPermission, hasRole } = useRolePermissions()

      expect(hasRole('property_manager')).toBe(true)
      expect(hasRole('admin')).toBe(false)
      expect(hasPermission('properties', 'create')).toBe(true)
      expect(hasPermission('properties', 'read')).toBe(true)
      expect(hasPermission('properties', 'delete')).toBe(false)
    })

    it('matches the API slug as well as the name-derived slug', () => {
      // The user context derives slug from the role name ("Agency Administrator" →
      // agency_administrator) and keeps the API's own slug (agency_admin) in metadata.
      const adminRole: UnifiedRole = {
        id: 'role-admin',
        name: 'Agency Administrator',
        slug: 'agency_administrator',
        description: '',
        category: RoleCategory.AGENCY,
        uiProfile: UIProfile.AGENCY_DASHBOARD,
        organizationLevel: 2,
        permissions: [],
        isSystemRole: false,
        metadata: { apiSlug: 'agency_admin' },
        createdAt: new Date().toISOString(),
        updatedAt: new Date().toISOString()
      }
      vi.mocked(useUserContext).mockReturnValue({
        userContext: { value: { allRoles: [adminRole], effectivePermissions: {} } }
      } as any)

      const { hasRole, isAgencyAdmin } = useRolePermissions()
      expect(hasRole('agency_admin')).toBe(true)
      expect(hasRole('agency_administrator')).toBe(true)
      expect(isAgencyAdmin.value).toBe(true)
    })

    it('treats the agency owner as an agency administrator', () => {
      const ownerRole = {
        id: 'role-owner', name: 'Agency Owner', slug: 'agency_owner', description: '',
        category: RoleCategory.AGENCY, uiProfile: UIProfile.AGENCY_DASHBOARD, organizationLevel: 1,
        permissions: [], isSystemRole: false, metadata: { apiSlug: 'agency_owner' },
        createdAt: new Date().toISOString(), updatedAt: new Date().toISOString()
      } as UnifiedRole
      vi.mocked(useUserContext).mockReturnValue({
        userContext: { value: { allRoles: [ownerRole], effectivePermissions: {} } }
      } as any)
      expect(useRolePermissions().isAgencyAdmin.value).toBe(true)
    })

    it('should handle role hierarchy and inheritance', () => {
      const parentRole: UnifiedRole = {
        id: 'parent-role',
        name: 'Manager',
        slug: 'manager',
        description: 'Base manager role',
        category: RoleCategory.AGENCY,
        uiProfile: UIProfile.AGENCY_DASHBOARD,
        organizationLevel: 1,
        permissions: [
          {
            id: 'perm-parent',
            name: 'Base Permission',
            slug: 'base:read',
            resource: 'base',
            action: 'read',
            scope: PermissionScope.ORGANIZATION
          }
        ],
        isSystemRole: false,
        metadata: {},
        createdAt: new Date().toISOString(),
        updatedAt: new Date().toISOString()
      }

      const childRole: UnifiedRole = {
        id: 'child-role',
        name: 'Property Manager',
        slug: 'property_manager',
        description: 'Property management role',
        category: RoleCategory.AGENCY,
        uiProfile: UIProfile.PROPERTY_DASHBOARD,
        organizationLevel: 2,
        parentRole: parentRole,
        permissions: [
          {
            id: 'perm-child',
            name: 'Property Permission',
            slug: 'properties:create',
            resource: 'properties',
            action: 'create',
            scope: PermissionScope.ORGANIZATION
          }
        ],
        isSystemRole: false,
        metadata: {},
        createdAt: new Date().toISOString(),
        updatedAt: new Date().toISOString()
      }

      const mockUserContext: UserContext = {
        user: {} as any,
        primaryRole: childRole,
        allRoles: [childRole],
        effectivePermissions: {
          base: ['read'],
          properties: ['create']
        },
        organizationContext: {} as any,
        userPreferences: {} as any,
        experienceLevel: 'expert',
        preferredWorkflow: 'express',
        deviceType: 'desktop'
      }

      vi.mocked(useUserContext).mockReturnValue({
        userContext: { value: mockUserContext }
      } as any)

      const { hasRole, hasPermission } = useRolePermissions()

      expect(hasRole('property_manager')).toBe(true)
      expect(hasRole('manager', true)).toBe(true) // Should find parent role
      expect(hasPermission('properties', 'create')).toBe(true)
      expect(hasPermission('base', 'read')).toBe(true) // Inherited permission
    })
  })

  describe('Role Category Helpers', () => {
    it('should correctly identify system admin users', () => {
      const systemAdminRole: UnifiedRole = {
        id: 'system-admin',
        name: 'System Administrator',
        slug: 'system_admin',
        description: 'Platform administrator',
        category: RoleCategory.SYSTEM,
        uiProfile: UIProfile.ADMIN_DASHBOARD,
        organizationLevel: 0,
        permissions: [],
        isSystemRole: true,
        metadata: {},
        createdAt: new Date().toISOString(),
        updatedAt: new Date().toISOString()
      }

      const mockUserContext: UserContext = {
        user: {} as any,
        primaryRole: systemAdminRole,
        allRoles: [systemAdminRole],
        effectivePermissions: {},
        organizationContext: {} as any,
        userPreferences: {} as any,
        experienceLevel: 'expert',
        preferredWorkflow: 'express',
        deviceType: 'desktop'
      }

      vi.mocked(useUserContext).mockReturnValue({
        userContext: { value: mockUserContext }
      } as any)

      const { isSystemAdmin, isAgencyAdmin, isPropertyManager } = useRolePermissions()

      expect(isSystemAdmin.value).toBe(true)
      expect(isAgencyAdmin.value).toBe(false)
      expect(isPropertyManager.value).toBe(false)
    })

    it('should correctly identify agency users', () => {
      const agencyAdminRole: UnifiedRole = {
        id: 'agency-admin',
        name: 'Agency Administrator',
        slug: 'agency_admin',
        description: 'Agency administrator',
        category: RoleCategory.AGENCY,
        uiProfile: UIProfile.AGENCY_DASHBOARD,
        organizationLevel: 1,
        permissions: [],
        isSystemRole: false,
        metadata: {},
        createdAt: new Date().toISOString(),
        updatedAt: new Date().toISOString()
      }

      const mockUserContext: UserContext = {
        user: {} as any,
        primaryRole: agencyAdminRole,
        allRoles: [agencyAdminRole],
        effectivePermissions: {},
        organizationContext: {} as any,
        userPreferences: {} as any,
        experienceLevel: 'expert',
        preferredWorkflow: 'express',
        deviceType: 'desktop'
      }

      vi.mocked(useUserContext).mockReturnValue({
        userContext: { value: mockUserContext }
      } as any)

      const { isAgencyAdmin, isSystemAdmin, isPropertyManager } = useRolePermissions()

      expect(isAgencyAdmin.value).toBe(true)
      expect(isSystemAdmin.value).toBe(false)
      expect(isPropertyManager.value).toBe(false)
    })

    it('should correctly identify external users', () => {
      const renterRole: UnifiedRole = {
        id: 'renter',
        name: 'Renter',
        slug: 'renter',
        description: 'Property renter',
        category: RoleCategory.EXTERNAL,
        uiProfile: UIProfile.RENTER_PORTAL,
        organizationLevel: 3,
        permissions: [],
        isSystemRole: false,
        metadata: {},
        createdAt: new Date().toISOString(),
        updatedAt: new Date().toISOString()
      }

      const mockUserContext: UserContext = {
        user: {} as any,
        primaryRole: renterRole,
        allRoles: [renterRole],
        effectivePermissions: {},
        organizationContext: {} as any,
        userPreferences: {} as any,
        experienceLevel: 'beginner',
        preferredWorkflow: 'guided',
        deviceType: 'mobile'
      }

      vi.mocked(useUserContext).mockReturnValue({
        userContext: { value: mockUserContext }
      } as any)

      const { isRenter, isPropertyOwner, isAgencyAdmin } = useRolePermissions()

      expect(isRenter.value).toBe(true)
      expect(isPropertyOwner.value).toBe(false)
      expect(isAgencyAdmin.value).toBe(false)
    })
  })

  describe('Permission Category Helpers', () => {
    it('should correctly identify management capabilities', () => {
      const managerRole: UnifiedRole = {
        id: 'manager',
        name: 'Property Manager',
        slug: 'property_manager',
        description: 'Property manager',
        category: RoleCategory.AGENCY,
        uiProfile: UIProfile.PROPERTY_DASHBOARD,
        organizationLevel: 2,
        permissions: [
          {
            id: 'perm-1',
            name: 'Create Users',
            slug: 'users:create',
            resource: 'users',
            action: 'create',
            scope: PermissionScope.ORGANIZATION
          },
          {
            id: 'perm-2',
            name: 'Update Properties',
            slug: 'properties:update',
            resource: 'properties',
            action: 'update',
            scope: PermissionScope.ORGANIZATION
          }
        ],
        isSystemRole: false,
        metadata: {},
        createdAt: new Date().toISOString(),
        updatedAt: new Date().toISOString()
      }

      const mockUserContext: UserContext = {
        user: {} as any,
        primaryRole: managerRole,
        allRoles: [managerRole],
        effectivePermissions: {
          users: ['create'],
          properties: ['update']
        },
        organizationContext: {} as any,
        userPreferences: {} as any,
        experienceLevel: 'intermediate',
        preferredWorkflow: 'standard',
        deviceType: 'desktop'
      }

      vi.mocked(useUserContext).mockReturnValue({
        userContext: { value: mockUserContext }
      } as any)

      const { canManageUsers, canManageProperties, canManageFinancials } = useRolePermissions()

      expect(canManageUsers.value).toBe(true)
      expect(canManageProperties.value).toBe(true)
      expect(canManageFinancials.value).toBe(false)
    })
  })

  describe('Contextual Permissions', () => {
    it('should handle contextual permission checks with organization scope', () => {
      const mockRole: UnifiedRole = {
        id: 'role-1',
        name: 'Property Manager',
        slug: 'property_manager',
        description: 'Property manager',
        category: RoleCategory.AGENCY,
        uiProfile: UIProfile.PROPERTY_DASHBOARD,
        organizationLevel: 2,
        permissions: [
          {
            id: 'perm-1',
            name: 'Update Users',
            slug: 'users:update',
            resource: 'users',
            action: 'update',
            scope: PermissionScope.ORGANIZATION
          }
        ],
        isSystemRole: false,
        metadata: {},
        createdAt: new Date().toISOString(),
        updatedAt: new Date().toISOString()
      }

      const mockUserContext: UserContext = {
        user: {
          id: 'user-1',
          tenantId: 'org-1'
        } as any,
        primaryRole: mockRole,
        allRoles: [mockRole],
        effectivePermissions: {
          users: ['update']
        },
        organizationContext: {
          organizationId: 'org-1'
        } as any,
        userPreferences: {} as any,
        experienceLevel: 'intermediate',
        preferredWorkflow: 'standard',
        deviceType: 'desktop'
      }

      vi.mocked(useUserContext).mockReturnValue({
        userContext: { value: mockUserContext }
      } as any)

      const { hasContextualPermission, canManageUser } = useRolePermissions()

      const context: PermissionContext = {
        userId: 'user-1',
        organizationId: 'org-1',
        resourceId: 'target-user'
      }

      expect(hasContextualPermission('users:update', context)).toBe(true)
      expect(canManageUser('target-user')).toBe(true)
    })

    it('should reject contextual permissions for different organizations', () => {
      const mockRole: UnifiedRole = {
        id: 'role-1',
        name: 'Property Manager',
        slug: 'property_manager',
        description: 'Property manager',
        category: RoleCategory.AGENCY,
        uiProfile: UIProfile.PROPERTY_DASHBOARD,
        organizationLevel: 2,
        permissions: [
          {
            id: 'perm-1',
            name: 'Update Users',
            slug: 'users:update',
            resource: 'users',
            action: 'update',
            scope: PermissionScope.ORGANIZATION
          }
        ],
        isSystemRole: false,
        metadata: {},
        createdAt: new Date().toISOString(),
        updatedAt: new Date().toISOString()
      }

      const mockUserContext: UserContext = {
        user: {
          id: 'user-1',
          tenantId: 'org-1'
        } as any,
        primaryRole: mockRole,
        allRoles: [mockRole],
        effectivePermissions: {
          users: ['update']
        },
        organizationContext: {
          organizationId: 'org-1'
        } as any,
        userPreferences: {} as any,
        experienceLevel: 'intermediate',
        preferredWorkflow: 'standard',
        deviceType: 'desktop'
      }

      vi.mocked(useUserContext).mockReturnValue({
        userContext: { value: mockUserContext }
      } as any)

      const { hasContextualPermission } = useRolePermissions()

      const context: PermissionContext = {
        userId: 'user-1',
        organizationId: 'org-2', // Different organization
        resourceId: 'target-user'
      }

      expect(hasContextualPermission('users:update', context)).toBe(false)
    })
  })

  describe('Detailed Permission Checking', () => {
    it('should provide detailed permission check results', () => {
      const mockRole: UnifiedRole = {
        id: 'role-1',
        name: 'Property Manager',
        slug: 'property_manager',
        description: 'Property manager',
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
            scope: PermissionScope.ORGANIZATION
          }
        ],
        isSystemRole: false,
        metadata: {},
        createdAt: new Date().toISOString(),
        updatedAt: new Date().toISOString()
      }

      const mockUserContext: UserContext = {
        user: {} as any,
        primaryRole: mockRole,
        allRoles: [mockRole],
        effectivePermissions: {
          properties: ['create']
        },
        organizationContext: {} as any,
        userPreferences: {} as any,
        experienceLevel: 'intermediate',
        preferredWorkflow: 'standard',
        deviceType: 'desktop'
      }

      vi.mocked(useUserContext).mockReturnValue({
        userContext: { value: mockUserContext }
      } as any)

      const { checkPermission } = useRolePermissions()

      const result = checkPermission('properties', 'create')

      expect(result.granted).toBe(true)
      expect(result.reason).toBe('Direct permission granted')
      expect(result.source).toBe('direct')
      expect(result.roleSource).toBe('property_manager')
      expect(result.scope).toBe(PermissionScope.ORGANIZATION)
    })

    it('should handle denied permissions correctly', () => {
      const mockRole: UnifiedRole = {
        id: 'role-1',
        name: 'Limited User',
        slug: 'limited_user',
        description: 'Limited user role',
        category: RoleCategory.EXTERNAL,
        uiProfile: UIProfile.RENTER_PORTAL,
        organizationLevel: 3,
        permissions: [
          {
            id: 'perm-1',
            name: 'Delete Properties',
            slug: 'properties:delete',
            resource: 'properties',
            action: 'delete',
            scope: PermissionScope.ORGANIZATION,
            denied: true
          }
        ],
        isSystemRole: false,
        metadata: {},
        createdAt: new Date().toISOString(),
        updatedAt: new Date().toISOString()
      }

      const mockUserContext: UserContext = {
        user: {} as any,
        primaryRole: mockRole,
        allRoles: [mockRole],
        effectivePermissions: {},
        organizationContext: {} as any,
        userPreferences: {} as any,
        experienceLevel: 'beginner',
        preferredWorkflow: 'guided',
        deviceType: 'mobile'
      }

      vi.mocked(useUserContext).mockReturnValue({
        userContext: { value: mockUserContext }
      } as any)

      const { checkPermission } = useRolePermissions()

      const result = checkPermission('properties', 'delete')

      expect(result.granted).toBe(false)
      expect(result.reason).toBe('Permission explicitly denied')
      expect(result.source).toBe('direct')
      expect(result.roleSource).toBe('limited_user')
    })
  })

  describe('Feature Access Control', () => {
    it('should correctly map features to permissions', () => {
      const mockRole: UnifiedRole = {
        id: 'role-1',
        name: 'Property Manager',
        slug: 'property_manager',
        description: 'Property manager',
        category: RoleCategory.AGENCY,
        uiProfile: UIProfile.PROPERTY_DASHBOARD,
        organizationLevel: 2,
        permissions: [
          {
            id: 'perm-1',
            name: 'Read Users',
            slug: 'users:read',
            resource: 'users',
            action: 'read',
            scope: PermissionScope.ORGANIZATION
          },
          {
            id: 'perm-2',
            name: 'Create Properties',
            slug: 'properties:create',
            resource: 'properties',
            action: 'create',
            scope: PermissionScope.ORGANIZATION
          }
        ],
        isSystemRole: false,
        metadata: {},
        createdAt: new Date().toISOString(),
        updatedAt: new Date().toISOString()
      }

      const mockUserContext: UserContext = {
        user: {} as any,
        primaryRole: mockRole,
        allRoles: [mockRole],
        effectivePermissions: {
          users: ['read'],
          properties: ['create']
        },
        organizationContext: {} as any,
        userPreferences: {} as any,
        experienceLevel: 'intermediate',
        preferredWorkflow: 'standard',
        deviceType: 'desktop'
      }

      vi.mocked(useUserContext).mockReturnValue({
        userContext: { value: mockUserContext }
      } as any)

      const { canAccess } = useRolePermissions()

      expect(canAccess('user_management')).toBe(true) // Has users:read
      expect(canAccess('property_management')).toBe(true) // Has properties:create
      expect(canAccess('financial_management')).toBe(false) // No financial permissions
      expect(canAccess('reports')).toBe(false) // No reports permissions
    })
  })

  describe('Role Utilities', () => {
    it('should provide role hierarchy utilities', () => {
      const role1: UnifiedRole = {
        id: 'role-1',
        name: 'Manager',
        slug: 'manager',
        description: 'Manager role',
        category: RoleCategory.AGENCY,
        uiProfile: UIProfile.AGENCY_DASHBOARD,
        organizationLevel: 1,
        permissions: [],
        isSystemRole: false,
        metadata: {},
        createdAt: new Date().toISOString(),
        updatedAt: new Date().toISOString()
      }

      const role2: UnifiedRole = {
        id: 'role-2',
        name: 'Admin',
        slug: 'admin',
        description: 'Admin role',
        category: RoleCategory.SYSTEM,
        uiProfile: UIProfile.ADMIN_DASHBOARD,
        organizationLevel: 0,
        permissions: [],
        isSystemRole: true,
        metadata: {},
        createdAt: new Date().toISOString(),
        updatedAt: new Date().toISOString()
      }

      const mockUserContext: UserContext = {
        user: {} as any,
        primaryRole: role1,
        allRoles: [role1, role2],
        effectivePermissions: {},
        organizationContext: {} as any,
        userPreferences: {} as any,
        experienceLevel: 'expert',
        preferredWorkflow: 'express',
        deviceType: 'desktop'
      }

      vi.mocked(useUserContext).mockReturnValue({
        userContext: { value: mockUserContext }
      } as any)

      const { 
        getPrimaryRole, 
        getAllRoles, 
        getRolesByCategory, 
        hasAnyRole, 
        hasAllRoles 
      } = useRolePermissions()

      expect(getPrimaryRole().slug).toBe('manager')
      expect(getAllRoles()).toHaveLength(2)
      expect(getRolesByCategory(RoleCategory.AGENCY)).toHaveLength(1)
      expect(getRolesByCategory(RoleCategory.SYSTEM)).toHaveLength(1)
      expect(hasAnyRole('manager', 'nonexistent')).toBe(true)
      expect(hasAnyRole('nonexistent', 'alsononexistent')).toBe(false)
      expect(hasAllRoles('manager', 'admin')).toBe(true)
      expect(hasAllRoles('manager', 'nonexistent')).toBe(false)
    })
  })
})