/**
 * Adaptive Interface Management Composable
 * 
 * Provides intelligent interface adaptation based on user context,
 * device type, experience level, and organizational role.
 */

import { computed, readonly } from 'vue'
import { useUserContext } from './useUserContext'
import { useRolePermissions } from './useRolePermissions'
import type { 
  AdaptiveInterface,
  UserContext
} from '@/types/roles'
import { 
  RoleCategory,
  UIProfile
} from '@/types/roles'

/**
 * Interface adaptation service
 */
class InterfaceAdapter {
  /**
   * Determines base configuration based on user context
   */
  static getBaseConfig(userContext: UserContext): AdaptiveInterface {
    const isAgencyRole = userContext.primaryRole?.category === RoleCategory.AGENCY
    const isSystemRole = userContext.primaryRole?.category === RoleCategory.SYSTEM
    const isExternalRole = userContext.primaryRole?.category === RoleCategory.EXTERNAL
    
    return {
      showAdvancedFeatures: isAgencyRole || isSystemRole,
      useGuidedFlow: isExternalRole || userContext.experienceLevel === 'beginner',
      enableQuickActions: userContext.experienceLevel === 'expert',
      simplifyNavigation: isExternalRole || userContext.deviceType === 'mobile',
      mobileOptimized: userContext.deviceType === 'mobile',
      layoutDensity: 'comfortable',
      navigationStyle: 'sidebar',
      workflowComplexity: isExternalRole ? 'simple' : 'standard',
      hideFeatures: [],
      emphasizeFeatures: []
    }
  }
  
  /**
   * Applies device-specific optimizations
   */
  static applyDeviceOptimizations(config: AdaptiveInterface, deviceType: string): void {
    switch (deviceType) {
      case 'mobile':
        config.mobileOptimized = true
        config.layoutDensity = 'compact'
        config.navigationStyle = 'hamburger'
        config.simplifyNavigation = true
        config.enableQuickActions = false // Disable on mobile for simplicity
        break
        
      case 'tablet':
        config.mobileOptimized = true
        config.layoutDensity = 'comfortable'
        config.navigationStyle = 'tabs'
        break
        
      case 'desktop':
        config.mobileOptimized = false
        config.layoutDensity = 'comfortable'
        config.navigationStyle = 'sidebar'
        break
    }
  }
  
  /**
   * Applies experience level adjustments
   */
  static applyExperienceAdjustments(config: AdaptiveInterface, experienceLevel: string): void {
    switch (experienceLevel) {
      case 'beginner':
        config.useGuidedFlow = true
        config.showAdvancedFeatures = false
        config.workflowComplexity = 'simple'
        config.enableQuickActions = false
        config.emphasizeFeatures = [...(config.emphasizeFeatures || []), 'help', 'guided_tour', 'tutorials']
        break
        
      case 'intermediate':
        config.showAdvancedFeatures = true
        config.enableQuickActions = true
        config.workflowComplexity = 'standard'
        break
        
      case 'expert':
        config.showAdvancedFeatures = true
        config.enableQuickActions = true
        config.workflowComplexity = 'advanced'
        config.useGuidedFlow = false
        config.emphasizeFeatures = [...(config.emphasizeFeatures || []), 'keyboard_shortcuts', 'bulk_actions', 'advanced_filters']
        break
    }
  }
  
  /**
   * Gets role-specific configuration
   */
  static getRoleSpecificConfig(uiProfile: UIProfile): Partial<AdaptiveInterface> {
    const configs: Record<UIProfile, Partial<AdaptiveInterface>> = {
      [UIProfile.ADMIN_DASHBOARD]: {
        showAdvancedFeatures: true,
        enableQuickActions: true,
        workflowComplexity: 'advanced',
        emphasizeFeatures: ['system_settings', 'user_management', 'analytics']
      },
      
      [UIProfile.AGENCY_DASHBOARD]: {
        showAdvancedFeatures: true,
        enableQuickActions: true,
        workflowComplexity: 'advanced',
        emphasizeFeatures: ['dashboard', 'reports', 'team_management']
      },
      
      [UIProfile.FINANCIAL_DASHBOARD]: {
        showAdvancedFeatures: true,
        enableQuickActions: true,
        workflowComplexity: 'advanced',
        emphasizeFeatures: ['financial_reports', 'payments', 'budgeting'],
        hideFeatures: ['property_creation', 'tenant_screening']
      },
      
      [UIProfile.PROPERTY_DASHBOARD]: {
        showAdvancedFeatures: true,
        enableQuickActions: true,
        workflowComplexity: 'standard',
        emphasizeFeatures: ['properties', 'tenants', 'maintenance', 'listings']
      },
      
      [UIProfile.OWNER_PORTAL]: {
        useGuidedFlow: true,
        simplifyNavigation: true,
        workflowComplexity: 'simple',
        emphasizeFeatures: ['my_properties', 'financial_summary', 'maintenance_requests'],
        hideFeatures: ['user_management', 'system_settings', 'tenant_creation']
      },
      
      [UIProfile.RENTER_PORTAL]: {
        useGuidedFlow: true,
        simplifyNavigation: true,
        workflowComplexity: 'simple',
        mobileOptimized: true,
        emphasizeFeatures: ['my_lease', 'payments', 'maintenance_requests', 'documents'],
        hideFeatures: ['property_management', 'user_management', 'financial_management']
      },
      
      [UIProfile.VENDOR_PORTAL]: {
        useGuidedFlow: true,
        simplifyNavigation: true,
        workflowComplexity: 'simple',
        emphasizeFeatures: ['work_orders', 'schedules', 'invoicing'],
        hideFeatures: ['property_creation', 'tenant_management', 'financial_reports']
      }
    }
    
    return configs[uiProfile] || {}
  }
  
  /**
   * Applies workflow preference adjustments
   */
  static applyWorkflowPreferences(config: AdaptiveInterface, workflowType: string): void {
    switch (workflowType) {
      case 'guided':
        config.useGuidedFlow = true
        config.showAdvancedFeatures = false
        config.emphasizeFeatures = [...(config.emphasizeFeatures || []), 'step_by_step', 'help_tooltips']
        break
        
      case 'express':
        config.useGuidedFlow = false
        config.enableQuickActions = true
        config.emphasizeFeatures = [...(config.emphasizeFeatures || []), 'quick_create', 'bulk_actions']
        break
        
      case 'custom':
        // Use defaults but allow full customization
        break
    }
  }
  
  /**
   * Main adaptation method
   */
  static adapt(userContext: UserContext, permissions: any): AdaptiveInterface {
    const config = this.getBaseConfig(userContext)
    
    // Apply role-specific configuration first
    const roleConfig = this.getRoleSpecificConfig(userContext.primaryRole?.uiProfile)
    Object.assign(config, roleConfig)
    
    // Apply experience adjustments
    this.applyExperienceAdjustments(config, userContext.experienceLevel)
    
    // Apply workflow preferences
    this.applyWorkflowPreferences(config, userContext.preferredWorkflow)
    
    // Apply device optimizations (these should override some settings for mobile)
    this.applyDeviceOptimizations(config, userContext.deviceType)
    
    // Apply permission-based restrictions (final step)
    this.applyPermissionRestrictions(config, permissions)
    
    return config
  }
  
  /**
   * Applies permission-based feature restrictions
   */
  private static applyPermissionRestrictions(config: AdaptiveInterface, permissions: any): void {
    const hideFeatures = [...(config.hideFeatures || [])]
    
    // Hide features based on missing permissions
    if (!permissions.canManageUsers) {
      hideFeatures.push('user_management', 'role_assignment')
    }
    
    if (!permissions.canManageProperties) {
      hideFeatures.push('property_creation', 'property_deletion')
    }
    
    if (!permissions.canManageFinancials) {
      hideFeatures.push('financial_management', 'payment_processing')
    }
    
    if (!permissions.canViewReports) {
      hideFeatures.push('reports', 'analytics')
    }
    
    if (!permissions.isSystemUser) {
      hideFeatures.push('system_settings', 'platform_management')
    }
    
    config.hideFeatures = hideFeatures
  }
}

/**
 * Feature visibility checker
 */
function isFeatureVisible(feature: string, config: AdaptiveInterface): boolean {
  return !config.hideFeatures?.includes(feature)
}

/**
 * Feature emphasis checker
 */
function isFeatureEmphasized(feature: string, config: AdaptiveInterface): boolean {
  return config.emphasizeFeatures?.includes(feature) || false
}

/**
 * Navigation complexity determiner
 */
function getNavigationComplexity(config: AdaptiveInterface): 'minimal' | 'standard' | 'full' {
  if (config.simplifyNavigation && config.workflowComplexity === 'simple') {
    return 'minimal'
  } else if (config.workflowComplexity === 'advanced' && config.showAdvancedFeatures) {
    return 'full'
  }
  return 'standard'
}

/**
 * Main composable for adaptive interface management
 */
export const useAdaptiveInterface = () => {
  const { userContext } = useUserContext()
  const permissions = useRolePermissions()
  
  const adaptiveConfig = computed((): AdaptiveInterface => {
    return InterfaceAdapter.adapt(userContext.value as UserContext, permissions)
  })
  
  // Feature visibility checks
  const isVisible = (feature: string): boolean => {
    return isFeatureVisible(feature, adaptiveConfig.value)
  }
  
  const isEmphasized = (feature: string): boolean => {
    return isFeatureEmphasized(feature, adaptiveConfig.value)
  }
  
  const shouldShowAdvanced = computed(() => adaptiveConfig.value.showAdvancedFeatures)
  const shouldUseGuidedFlow = computed(() => adaptiveConfig.value.useGuidedFlow)
  const shouldEnableQuickActions = computed(() => adaptiveConfig.value.enableQuickActions)
  const shouldSimplifyNavigation = computed(() => adaptiveConfig.value.simplifyNavigation)
  const isMobileOptimized = computed(() => adaptiveConfig.value.mobileOptimized)
  
  const layoutDensity = computed(() => adaptiveConfig.value.layoutDensity)
  const navigationStyle = computed(() => adaptiveConfig.value.navigationStyle)
  const workflowComplexity = computed(() => adaptiveConfig.value.workflowComplexity)
  
  const navigationComplexity = computed(() => getNavigationComplexity(adaptiveConfig.value))
  
  // CSS class generators for easy styling
  const getLayoutClasses = computed(() => ({
    'layout--mobile': isMobileOptimized.value,
    'layout--compact': layoutDensity.value === 'compact',
    'layout--comfortable': layoutDensity.value === 'comfortable',
    'layout--spacious': layoutDensity.value === 'spacious',
    'layout--simplified': shouldSimplifyNavigation.value,
    'layout--advanced': shouldShowAdvanced.value
  }))
  
  const getNavigationClasses = computed(() => ({
    'nav--sidebar': navigationStyle.value === 'sidebar',
    'nav--tabs': navigationStyle.value === 'tabs',
    'nav--hamburger': navigationStyle.value === 'hamburger',
    'nav--minimal': navigationComplexity.value === 'minimal',
    'nav--standard': navigationComplexity.value === 'standard',
    'nav--full': navigationComplexity.value === 'full'
  }))
  
  const getWorkflowClasses = computed(() => ({
    'workflow--simple': workflowComplexity.value === 'simple',
    'workflow--standard': workflowComplexity.value === 'standard',
    'workflow--advanced': workflowComplexity.value === 'advanced',
    'workflow--guided': shouldUseGuidedFlow.value,
    'workflow--quick': shouldEnableQuickActions.value
  }))
  
  return {
    // Core configuration
    adaptiveConfig: readonly(adaptiveConfig),
    
    // Feature checks
    isVisible: readonly(isVisible),
    isEmphasized: readonly(isEmphasized),
    
    // Configuration flags
    shouldShowAdvanced: readonly(shouldShowAdvanced),
    shouldUseGuidedFlow: readonly(shouldUseGuidedFlow),
    shouldEnableQuickActions: readonly(shouldEnableQuickActions),
    shouldSimplifyNavigation: readonly(shouldSimplifyNavigation),
    isMobileOptimized: readonly(isMobileOptimized),
    
    // Layout properties
    layoutDensity: readonly(layoutDensity),
    navigationStyle: readonly(navigationStyle),
    workflowComplexity: readonly(workflowComplexity),
    navigationComplexity: readonly(navigationComplexity),
    
    // CSS class helpers
    getLayoutClasses: readonly(getLayoutClasses),
    getNavigationClasses: readonly(getNavigationClasses),
    getWorkflowClasses: readonly(getWorkflowClasses)
  }
}