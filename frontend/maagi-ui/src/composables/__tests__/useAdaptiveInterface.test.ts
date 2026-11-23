/**
 * Unit Tests for useAdaptiveInterface Composable
 */

import { describe, it, expect, beforeEach, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { useAdaptiveInterface } from '../useAdaptiveInterface'
import { useUserContext } from '../useUserContext'
import { useRolePermissions } from '../useRolePermissions'
import type { UserContext } from '@/types/roles'
import { RoleCategory, UIProfile } from '@/types/roles'

// Mock the dependencies
vi.mock('../useUserContext', () => ({
  useUserContext: vi.fn()
}))

vi.mock('../useRolePermissions', () => ({
  useRolePermissions: vi.fn()
}))

describe('useAdaptiveInterface', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  describe('Agency User Interface Adaptation', () => {
    it('should configure advanced interface for agency admin users', () => {
      const mockUserContext: UserContext = {
        user: {} as any,
        primaryRole: {
          id: 'agency-admin',
          name: 'Agency Administrator',
          slug: 'agency_admin',
          category: RoleCategory.AGENCY,
          uiProfile: UIProfile.AGENCY_DASHBOARD,
          organizationLevel: 1,
          permissions: [],
          isSystemRole: false,
          metadata: {},
          createdAt: new Date().toISOString(),
          updatedAt: new Date().toISOString()
        },
        allRoles: [],
        effectivePermissions: {},
        organizationContext: {} as any,
        userPreferences: {
          experienceLevel: 'expert',
          workflowType: 'express'
        } as any,
        experienceLevel: 'expert',
        preferredWorkflow: 'express',
        deviceType: 'desktop'
      }

      const mockPermissions = {
        canManageUsers: true,
        canManageProperties: true,
        canManageFinancials: true,
        canViewReports: true,
        isSystemUser: false
      }

      vi.mocked(useUserContext).mockReturnValue({
        userContext: { value: mockUserContext }
      } as any)

      vi.mocked(useRolePermissions).mockReturnValue(mockPermissions as any)

      const {
        adaptiveConfig,
        shouldShowAdvanced,
        shouldUseGuidedFlow,
        shouldEnableQuickActions,
        workflowComplexity
      } = useAdaptiveInterface()

      expect(shouldShowAdvanced.value).toBe(true)
      expect(shouldUseGuidedFlow.value).toBe(false)
      expect(shouldEnableQuickActions.value).toBe(true)
      expect(workflowComplexity.value).toBe('advanced')
      expect(adaptiveConfig.value.emphasizeFeatures).toContain('dashboard')
      expect(adaptiveConfig.value.emphasizeFeatures).toContain('reports')
    })

    it('should configure property manager interface appropriately', () => {
      const mockUserContext: UserContext = {
        user: {} as any,
        primaryRole: {
          id: 'property-manager',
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
        allRoles: [],
        effectivePermissions: {},
        organizationContext: {} as any,
        userPreferences: {
          experienceLevel: 'intermediate',
          workflowType: 'standard'
        } as any,
        experienceLevel: 'intermediate',
        preferredWorkflow: 'standard',
        deviceType: 'desktop'
      }

      const mockPermissions = {
        canManageUsers: false,
        canManageProperties: true,
        canManageFinancials: false,
        canViewReports: true,
        isSystemUser: false
      }

      vi.mocked(useUserContext).mockReturnValue({
        userContext: { value: mockUserContext }
      } as any)

      vi.mocked(useRolePermissions).mockReturnValue(mockPermissions as any)

      const {
        adaptiveConfig,
        shouldShowAdvanced,
        shouldEnableQuickActions,
        workflowComplexity
      } = useAdaptiveInterface()

      expect(shouldShowAdvanced.value).toBe(true)
      expect(shouldEnableQuickActions.value).toBe(true)
      expect(workflowComplexity.value).toBe('standard')
      expect(adaptiveConfig.value.emphasizeFeatures).toContain('properties')
      expect(adaptiveConfig.value.emphasizeFeatures).toContain('tenants')
      expect(adaptiveConfig.value.emphasizeFeatures).toContain('maintenance')
    })
  })

  describe('External User Interface Adaptation', () => {
    it('should configure simplified interface for property owners', () => {
      const mockUserContext: UserContext = {
        user: {} as any,
        primaryRole: {
          id: 'property-owner',
          name: 'Property Owner',
          slug: 'property_owner',
          category: RoleCategory.EXTERNAL,
          uiProfile: UIProfile.OWNER_PORTAL,
          organizationLevel: 3,
          permissions: [],
          isSystemRole: false,
          metadata: {},
          createdAt: new Date().toISOString(),
          updatedAt: new Date().toISOString()
        },
        allRoles: [],
        effectivePermissions: {},
        organizationContext: {} as any,
        userPreferences: {
          experienceLevel: 'beginner',
          workflowType: 'guided'
        } as any,
        experienceLevel: 'beginner',
        preferredWorkflow: 'guided',
        deviceType: 'desktop'
      }

      const mockPermissions = {
        canManageUsers: false,
        canManageProperties: false,
        canManageFinancials: false,
        canViewReports: false,
        isSystemUser: false
      }

      vi.mocked(useUserContext).mockReturnValue({
        userContext: { value: mockUserContext }
      } as any)

      vi.mocked(useRolePermissions).mockReturnValue(mockPermissions as any)

      const {
        adaptiveConfig,
        shouldShowAdvanced,
        shouldUseGuidedFlow,
        shouldSimplifyNavigation,
        workflowComplexity
      } = useAdaptiveInterface()

      expect(shouldShowAdvanced.value).toBe(false)
      expect(shouldUseGuidedFlow.value).toBe(true)
      expect(shouldSimplifyNavigation.value).toBe(true)
      expect(workflowComplexity.value).toBe('simple')
      expect(adaptiveConfig.value.emphasizeFeatures).toContain('my_properties')
      expect(adaptiveConfig.value.emphasizeFeatures).toContain('financial_summary')
      expect(adaptiveConfig.value.hideFeatures).toContain('user_management')
      expect(adaptiveConfig.value.hideFeatures).toContain('system_settings')
    })

    it('should configure renter portal interface', () => {
      const mockUserContext: UserContext = {
        user: {} as any,
        primaryRole: {
          id: 'renter',
          name: 'Renter',
          slug: 'renter',
          category: RoleCategory.EXTERNAL,
          uiProfile: UIProfile.RENTER_PORTAL,
          organizationLevel: 3,
          permissions: [],
          isSystemRole: false,
          metadata: {},
          createdAt: new Date().toISOString(),
          updatedAt: new Date().toISOString()
        },
        allRoles: [],
        effectivePermissions: {},
        organizationContext: {} as any,
        userPreferences: {
          experienceLevel: 'beginner',
          workflowType: 'guided'
        } as any,
        experienceLevel: 'beginner',
        preferredWorkflow: 'guided',
        deviceType: 'mobile'
      }

      const mockPermissions = {
        canManageUsers: false,
        canManageProperties: false,
        canManageFinancials: false,
        canViewReports: false,
        isSystemUser: false
      }

      vi.mocked(useUserContext).mockReturnValue({
        userContext: { value: mockUserContext }
      } as any)

      vi.mocked(useRolePermissions).mockReturnValue(mockPermissions as any)

      const {
        adaptiveConfig,
        shouldUseGuidedFlow,
        shouldSimplifyNavigation,
        isMobileOptimized,
        layoutDensity,
        navigationStyle
      } = useAdaptiveInterface()

      expect(shouldUseGuidedFlow.value).toBe(true)
      expect(shouldSimplifyNavigation.value).toBe(true)
      expect(isMobileOptimized.value).toBe(true)
      expect(layoutDensity.value).toBe('compact')
      expect(navigationStyle.value).toBe('hamburger')
      expect(adaptiveConfig.value.emphasizeFeatures).toContain('my_lease')
      expect(adaptiveConfig.value.emphasizeFeatures).toContain('payments')
      expect(adaptiveConfig.value.hideFeatures).toContain('property_management')
    })
  })

  describe('Device-Specific Adaptations', () => {
    it('should optimize interface for mobile devices', () => {
      const mockUserContext: UserContext = {
        user: {} as any,
        primaryRole: {
          id: 'property-manager',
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
        allRoles: [],
        effectivePermissions: {},
        organizationContext: {} as any,
        userPreferences: {
          experienceLevel: 'expert',
          workflowType: 'express'
        } as any,
        experienceLevel: 'expert',
        preferredWorkflow: 'express',
        deviceType: 'mobile'
      }

      const mockPermissions = {
        canManageProperties: true,
        isSystemUser: false
      }

      vi.mocked(useUserContext).mockReturnValue({
        userContext: { value: mockUserContext }
      } as any)

      vi.mocked(useRolePermissions).mockReturnValue(mockPermissions as any)

      const {
        isMobileOptimized,
        layoutDensity,
        navigationStyle,
        shouldSimplifyNavigation,
        shouldEnableQuickActions
      } = useAdaptiveInterface()

      expect(isMobileOptimized.value).toBe(true)
      expect(layoutDensity.value).toBe('compact')
      expect(navigationStyle.value).toBe('hamburger')
      expect(shouldSimplifyNavigation.value).toBe(true)
      expect(shouldEnableQuickActions.value).toBe(false) // Disabled on mobile for simplicity
    })

    it('should optimize interface for tablet devices', () => {
      const mockUserContext: UserContext = {
        user: {} as any,
        primaryRole: {
          id: 'property-manager',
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
        allRoles: [],
        effectivePermissions: {},
        organizationContext: {} as any,
        userPreferences: {
          experienceLevel: 'intermediate',
          workflowType: 'standard'
        } as any,
        experienceLevel: 'intermediate',
        preferredWorkflow: 'standard',
        deviceType: 'tablet'
      }

      const mockPermissions = {}

      vi.mocked(useUserContext).mockReturnValue({
        userContext: { value: mockUserContext }
      } as any)

      vi.mocked(useRolePermissions).mockReturnValue(mockPermissions as any)

      const {
        isMobileOptimized,
        layoutDensity,
        navigationStyle
      } = useAdaptiveInterface()

      expect(isMobileOptimized.value).toBe(true)
      expect(layoutDensity.value).toBe('comfortable')
      expect(navigationStyle.value).toBe('tabs')
    })

    it('should provide full desktop interface', () => {
      const mockUserContext: UserContext = {
        user: {} as any,
        primaryRole: {
          id: 'agency-admin',
          name: 'Agency Administrator',
          slug: 'agency_admin',
          category: RoleCategory.AGENCY,
          uiProfile: UIProfile.AGENCY_DASHBOARD,
          organizationLevel: 1,
          permissions: [],
          isSystemRole: false,
          metadata: {},
          createdAt: new Date().toISOString(),
          updatedAt: new Date().toISOString()
        },
        allRoles: [],
        effectivePermissions: {},
        organizationContext: {} as any,
        userPreferences: {
          experienceLevel: 'expert',
          workflowType: 'express'
        } as any,
        experienceLevel: 'expert',
        preferredWorkflow: 'express',
        deviceType: 'desktop'
      }

      const mockPermissions = {}

      vi.mocked(useUserContext).mockReturnValue({
        userContext: { value: mockUserContext }
      } as any)

      vi.mocked(useRolePermissions).mockReturnValue(mockPermissions as any)

      const {
        isMobileOptimized,
        layoutDensity,
        navigationStyle
      } = useAdaptiveInterface()

      expect(isMobileOptimized.value).toBe(false)
      expect(layoutDensity.value).toBe('comfortable')
      expect(navigationStyle.value).toBe('sidebar')
    })
  })

  describe('Experience Level Adaptations', () => {
    it('should configure interface for beginner users', () => {
      const mockUserContext: UserContext = {
        user: {} as any,
        primaryRole: {
          id: 'renter',
          name: 'Renter',
          slug: 'renter',
          category: RoleCategory.EXTERNAL,
          uiProfile: UIProfile.RENTER_PORTAL,
          organizationLevel: 3,
          permissions: [],
          isSystemRole: false,
          metadata: {},
          createdAt: new Date().toISOString(),
          updatedAt: new Date().toISOString()
        },
        allRoles: [],
        effectivePermissions: {},
        organizationContext: {} as any,
        userPreferences: {
          experienceLevel: 'beginner',
          workflowType: 'guided'
        } as any,
        experienceLevel: 'beginner',
        preferredWorkflow: 'guided',
        deviceType: 'desktop'
      }

      const mockPermissions = {}

      vi.mocked(useUserContext).mockReturnValue({
        userContext: { value: mockUserContext }
      } as any)

      vi.mocked(useRolePermissions).mockReturnValue(mockPermissions as any)

      const {
        adaptiveConfig,
        shouldShowAdvanced,
        shouldUseGuidedFlow,
        shouldEnableQuickActions,
        workflowComplexity
      } = useAdaptiveInterface()

      expect(shouldShowAdvanced.value).toBe(false)
      expect(shouldUseGuidedFlow.value).toBe(true)
      expect(shouldEnableQuickActions.value).toBe(false)
      expect(workflowComplexity.value).toBe('simple')
      expect(adaptiveConfig.value.emphasizeFeatures).toContain('help')
      expect(adaptiveConfig.value.emphasizeFeatures).toContain('guided_tour')
    })

    it('should configure interface for expert users', () => {
      const mockUserContext: UserContext = {
        user: {} as any,
        primaryRole: {
          id: 'agency-admin',
          name: 'Agency Administrator',
          slug: 'agency_admin',
          category: RoleCategory.AGENCY,
          uiProfile: UIProfile.AGENCY_DASHBOARD,
          organizationLevel: 1,
          permissions: [],
          isSystemRole: false,
          metadata: {},
          createdAt: new Date().toISOString(),
          updatedAt: new Date().toISOString()
        },
        allRoles: [],
        effectivePermissions: {},
        organizationContext: {} as any,
        userPreferences: {
          experienceLevel: 'expert',
          workflowType: 'express'
        } as any,
        experienceLevel: 'expert',
        preferredWorkflow: 'express',
        deviceType: 'desktop'
      }

      const mockPermissions = {}

      vi.mocked(useUserContext).mockReturnValue({
        userContext: { value: mockUserContext }
      } as any)

      vi.mocked(useRolePermissions).mockReturnValue(mockPermissions as any)

      const {
        adaptiveConfig,
        shouldShowAdvanced,
        shouldUseGuidedFlow,
        shouldEnableQuickActions,
        workflowComplexity
      } = useAdaptiveInterface()

      expect(shouldShowAdvanced.value).toBe(true)
      expect(shouldUseGuidedFlow.value).toBe(false)
      expect(shouldEnableQuickActions.value).toBe(true)
      expect(workflowComplexity.value).toBe('advanced')
      expect(adaptiveConfig.value.emphasizeFeatures).toContain('keyboard_shortcuts')
      expect(adaptiveConfig.value.emphasizeFeatures).toContain('bulk_actions')
    })
  })

  describe('Permission-Based Feature Restrictions', () => {
    it('should hide features based on missing permissions', () => {
      const mockUserContext: UserContext = {
        user: {} as any,
        primaryRole: {
          id: 'limited-user',
          name: 'Limited User',
          slug: 'limited_user',
          category: RoleCategory.EXTERNAL,
          uiProfile: UIProfile.RENTER_PORTAL,
          organizationLevel: 3,
          permissions: [],
          isSystemRole: false,
          metadata: {},
          createdAt: new Date().toISOString(),
          updatedAt: new Date().toISOString()
        },
        allRoles: [],
        effectivePermissions: {},
        organizationContext: {} as any,
        userPreferences: {
          experienceLevel: 'intermediate',
          workflowType: 'standard'
        } as any,
        experienceLevel: 'intermediate',
        preferredWorkflow: 'standard',
        deviceType: 'desktop'
      }

      const mockPermissions = {
        canManageUsers: false,
        canManageProperties: false,
        canManageFinancials: false,
        canViewReports: false,
        isSystemUser: false
      }

      vi.mocked(useUserContext).mockReturnValue({
        userContext: { value: mockUserContext }
      } as any)

      vi.mocked(useRolePermissions).mockReturnValue(mockPermissions as any)

      const { adaptiveConfig } = useAdaptiveInterface()

      expect(adaptiveConfig.value.hideFeatures).toContain('user_management')
      expect(adaptiveConfig.value.hideFeatures).toContain('role_assignment')
      expect(adaptiveConfig.value.hideFeatures).toContain('property_creation')
      expect(adaptiveConfig.value.hideFeatures).toContain('financial_management')
      expect(adaptiveConfig.value.hideFeatures).toContain('reports')
      expect(adaptiveConfig.value.hideFeatures).toContain('system_settings')
    })

    it('should show features when user has appropriate permissions', () => {
      const mockUserContext: UserContext = {
        user: {} as any,
        primaryRole: {
          id: 'super-admin',
          name: 'Super Administrator',
          slug: 'super_admin',
          category: RoleCategory.SYSTEM,
          uiProfile: UIProfile.ADMIN_DASHBOARD,
          organizationLevel: 0,
          permissions: [],
          isSystemRole: true,
          metadata: {},
          createdAt: new Date().toISOString(),
          updatedAt: new Date().toISOString()
        },
        allRoles: [],
        effectivePermissions: {},
        organizationContext: {} as any,
        userPreferences: {
          experienceLevel: 'expert',
          workflowType: 'express'
        } as any,
        experienceLevel: 'expert',
        preferredWorkflow: 'express',
        deviceType: 'desktop'
      }

      const mockPermissions = {
        canManageUsers: true,
        canManageProperties: true,
        canManageFinancials: true,
        canViewReports: true,
        isSystemUser: true
      }

      vi.mocked(useUserContext).mockReturnValue({
        userContext: { value: mockUserContext }
      } as any)

      vi.mocked(useRolePermissions).mockReturnValue(mockPermissions as any)

      const { adaptiveConfig } = useAdaptiveInterface()

      // Should not hide any features due to permissions
      expect(adaptiveConfig.value.hideFeatures).not.toContain('user_management')
      expect(adaptiveConfig.value.hideFeatures).not.toContain('property_creation')
      expect(adaptiveConfig.value.hideFeatures).not.toContain('financial_management')
      expect(adaptiveConfig.value.hideFeatures).not.toContain('reports')
      expect(adaptiveConfig.value.hideFeatures).not.toContain('system_settings')
    })
  })

  describe('CSS Class Generators', () => {
    it('should generate appropriate layout CSS classes', () => {
      const mockUserContext: UserContext = {
        user: {} as any,
        primaryRole: {
          id: 'agency-admin',
          name: 'Agency Administrator',
          slug: 'agency_admin',
          category: RoleCategory.AGENCY,
          uiProfile: UIProfile.AGENCY_DASHBOARD,
          organizationLevel: 1,
          permissions: [],
          isSystemRole: false,
          metadata: {},
          createdAt: new Date().toISOString(),
          updatedAt: new Date().toISOString()
        },
        allRoles: [],
        effectivePermissions: {},
        organizationContext: {} as any,
        userPreferences: {
          experienceLevel: 'expert',
          workflowType: 'express'
        } as any,
        experienceLevel: 'expert',
        preferredWorkflow: 'express',
        deviceType: 'mobile'
      }

      const mockPermissions = {}

      vi.mocked(useUserContext).mockReturnValue({
        userContext: { value: mockUserContext }
      } as any)

      vi.mocked(useRolePermissions).mockReturnValue(mockPermissions as any)

      const { 
        getLayoutClasses, 
        getNavigationClasses, 
        getWorkflowClasses, 
        adaptiveConfig,
        navigationComplexity,
        shouldSimplifyNavigation,
        workflowComplexity
      } = useAdaptiveInterface()

      expect(getLayoutClasses.value['layout--mobile']).toBe(true)
      expect(getLayoutClasses.value['layout--compact']).toBe(true)
      expect(getLayoutClasses.value['layout--advanced']).toBe(true)

      expect(getNavigationClasses.value['nav--hamburger']).toBe(true)
      // Mobile + advanced expert results in 'full' complexity despite mobile optimization
      expect(getNavigationClasses.value['nav--full']).toBe(true)

      expect(getWorkflowClasses.value['workflow--advanced']).toBe(true)
      expect(getWorkflowClasses.value['workflow--quick']).toBe(false) // Disabled on mobile
    })
  })

  describe('Feature Visibility and Emphasis', () => {
    it('should correctly determine feature visibility', () => {
      const mockUserContext: UserContext = {
        user: {} as any,
        primaryRole: {
          id: 'renter',
          name: 'Renter',
          slug: 'renter',
          category: RoleCategory.EXTERNAL,
          uiProfile: UIProfile.RENTER_PORTAL,
          organizationLevel: 3,
          permissions: [],
          isSystemRole: false,
          metadata: {},
          createdAt: new Date().toISOString(),
          updatedAt: new Date().toISOString()
        },
        allRoles: [],
        effectivePermissions: {},
        organizationContext: {} as any,
        userPreferences: {
          experienceLevel: 'beginner',
          workflowType: 'guided'
        } as any,
        experienceLevel: 'beginner',
        preferredWorkflow: 'guided',
        deviceType: 'mobile'
      }

      const mockPermissions = {
        canManageUsers: false,
        canManageProperties: false,
        canManageFinancials: false,
        canViewReports: false,
        isSystemUser: false
      }

      vi.mocked(useUserContext).mockReturnValue({
        userContext: { value: mockUserContext }
      } as any)

      vi.mocked(useRolePermissions).mockReturnValue(mockPermissions as any)

      const { isVisible, isEmphasized } = useAdaptiveInterface()

      expect(isVisible('my_lease')).toBe(true) // Should be visible for renters
      expect(isVisible('property_management')).toBe(false) // Hidden in renter portal
      expect(isVisible('user_management')).toBe(false) // No permission

      expect(isEmphasized('my_lease')).toBe(true) // Emphasized for renters
      expect(isEmphasized('payments')).toBe(true) // Emphasized for renters
      expect(isEmphasized('help')).toBe(true) // Emphasized for beginners
    })
  })
})