/**
 * Unified Role-Based System Type Definitions
 * 
 * This file defines the enhanced role system that replaces the dual userType/roles approach
 * with a single, flexible role-based system supporting organizational hierarchies.
 */

export enum RoleCategory {
  SYSTEM = 'system',              // Platform administration
  AGENCY = 'agency',              // Agency internal roles  
  EXTERNAL = 'external',          // Property owners, tenants
  SERVICE = 'service'             // Vendors, contractors
}

export enum UIProfile {
  ADMIN_DASHBOARD = 'admin_dashboard',
  AGENCY_DASHBOARD = 'agency_dashboard',
  FINANCIAL_DASHBOARD = 'financial_dashboard', 
  PROPERTY_DASHBOARD = 'property_dashboard',
  OWNER_PORTAL = 'owner_portal',
  RENTER_PORTAL = 'renter_portal',
  VENDOR_PORTAL = 'vendor_portal'
}

export enum PermissionScope {
  OWN = 'own',                    // Own records only
  DEPARTMENT = 'department',      // Department level
  ORGANIZATION = 'organization',  // Organization level  
  GLOBAL = 'global'              // Global access
}

export interface Permission {
  id: string
  name: string
  slug: string                    // Standardized identifier (e.g., "properties:create")
  resource: string               // Resource being accessed (e.g., "properties")
  action: string                 // Action being performed (e.g., "create")
  scope: PermissionScope        // Scope of access
  description?: string
  inherited?: boolean           // Whether this permission is inherited from parent role
  denied?: boolean             // Whether this permission is explicitly denied
}

export interface RoleMetadata {
  department?: string           // Agency department (e.g., "property_management")
  canManageRoles?: string[]    // Which roles this role can assign/manage
  maxProperties?: number       // Business rule constraints
  workflowPreferences?: {
    defaultComplexity: 'simple' | 'standard' | 'advanced'
    preferredLayout: 'compact' | 'comfortable' | 'spacious'
    enableQuickActions: boolean
  }
  uiCustomization?: {
    hiddenFeatures?: string[]
    enabledAdvancedFeatures?: string[]
    defaultNavigation?: string
  }
}

export interface UnifiedRole {
  id: string
  name: string                  // Display name (e.g., "Property Manager")
  slug: string                  // Unique identifier (e.g., "property_manager")
  description: string
  category: RoleCategory        // Role category for grouping
  uiProfile: UIProfile         // Determines which UI interface to show
  organizationLevel: number    // Hierarchy level (0=platform, 1=org, 2=dept, 3=individual)
  permissions: Permission[]    // Direct permissions assigned to this role
  parentRole?: UnifiedRole    // Parent role for inheritance
  childRoles?: UnifiedRole[]  // Child roles (computed)
  isSystemRole: boolean       // Protected from modification
  metadata: RoleMetadata      // Additional role configuration
  createdAt: string
  updatedAt: string
}

export interface UserPreferences {
  language: 'en' | 'fr'
  workflowType: 'guided' | 'express' | 'custom'
  experienceLevel: 'beginner' | 'intermediate' | 'expert'
  layoutDensity: 'compact' | 'comfortable' | 'spacious'
  navigationStyle: 'sidebar' | 'tabs' | 'hamburger'
  enableQuickActions: boolean
  mobileOptimizations: boolean
  theme?: 'light' | 'dark' | 'auto'
  timezone?: string
}

export interface OrganizationContext {
  organizationId: string       // Agency/organization ID
  organizationName: string     // Agency name
  organizationType: 'agency' | 'individual_owner' | 'service_provider'
  department?: {
    id: string
    name: string
    slug: string
  }
  managingAgencyId?: string   // For external users (property owners, tenants)
  clientType?: 'property_owner' | 'renter' | 'vendor'
}

export interface UserContext {
  user: EnhancedUser
  primaryRole: UnifiedRole     // Main role determining UI behavior
  allRoles: UnifiedRole[]     // All assigned roles
  effectivePermissions: Record<string, string[]>  // Computed permissions
  organizationContext: OrganizationContext
  userPreferences: UserPreferences
  experienceLevel: 'beginner' | 'intermediate' | 'expert'
  preferredWorkflow: 'guided' | 'express' | 'custom'
  deviceType: 'mobile' | 'tablet' | 'desktop'
  currentTask?: string
}

// Enhanced user interface that will replace the current User interface
export interface EnhancedUser {
  id: string
  email: string
  firstName: string
  lastName: string
  phone?: string
  status: UserStatus
  tenantId: string             // Organization/agency ID
  lastLoginAt?: string
  emailVerifiedAt?: string
  preferredLanguage: 'en' | 'fr'
  roles: UnifiedRole[]         // All assigned roles with full hierarchy
  primaryRole: UnifiedRole     // Main role for UI determination
  effectivePermissions: Record<string, string[]>  // Computed permissions including inherited
  organizationContext: OrganizationContext
  userPreferences: UserPreferences

  // Platform admin and role information (from backend authorization system)
  isPlatformAdmin?: boolean    // True if user has cross-tenant access (system tenant + admin role)
  roleSlugs?: string[]         // Array of role slugs for quick role checking

  // Computed properties
  fullName?: string
  initials?: string
  isOnline?: boolean

  // Legacy compatibility (will be removed)
  userType?: string           // @deprecated - use primaryRole.slug instead
}

export type UserStatus = 
  | 'active'
  | 'inactive'
  | 'suspended'
  | 'pending'
  | 'invited'

// Adaptive interface configuration
export interface AdaptiveInterface {
  showAdvancedFeatures: boolean
  useGuidedFlow: boolean
  enableQuickActions: boolean
  simplifyNavigation: boolean
  mobileOptimized: boolean
  layoutDensity: 'compact' | 'comfortable' | 'spacious'
  navigationStyle: 'sidebar' | 'tabs' | 'hamburger'
  workflowComplexity: 'simple' | 'standard' | 'advanced'
  hideFeatures?: string[]      // Features to hide for this user context
  emphasizeFeatures?: string[] // Features to highlight for this user context
}

// Role hierarchy utilities
export interface RoleHierarchy {
  role: UnifiedRole
  parent?: RoleHierarchy
  children: RoleHierarchy[]
  depth: number
  path: string[]              // Array of role slugs from root to this role
}

// Permission evaluation context
export interface PermissionContext {
  userId: string
  organizationId: string
  departmentId?: string
  resourceId?: string         // ID of specific resource being accessed
  resourceOwner?: string      // Owner of the resource
  additionalContext?: Record<string, any>
}

// Role assignment request
export interface RoleAssignmentRequest {
  userId: string
  roleId: string
  assignedBy: string
  reason: string
  effectiveFrom?: string
  expiresAt?: string
  metadata?: Record<string, any>
}

// Permission check result
export interface PermissionCheckResult {
  granted: boolean
  reason: string
  source: 'direct' | 'inherited' | 'contextual'
  roleSource?: string         // Which role provided the permission
  scope: PermissionScope
  conditions?: Record<string, any>
}

// Commonly used role slugs as constants
export const ROLE_SLUGS = {
  // System roles
  PLATFORM_ADMINISTRATOR: 'platform_administrator',
  SYSTEM_ADMIN: 'system_admin',
  PLATFORM_SUPPORT: 'platform_support',
  
  // Agency executive roles
  AGENCY_OWNER: 'agency_owner',
  AGENCY_ADMIN: 'agency_admin',
  OPERATIONS_DIRECTOR: 'operations_director',
  
  // Property management roles
  PROPERTY_MANAGER: 'property_manager',
  ASSISTANT_PROPERTY_MANAGER: 'assistant_property_manager',
  LEASING_AGENT: 'leasing_agent',
  LEASING_COORDINATOR: 'leasing_coordinator',
  
  // Financial roles
  FINANCE_MANAGER: 'finance_manager',
  ACCOUNTANT: 'accountant',
  BILLING_SPECIALIST: 'billing_specialist',
  
  // Maintenance roles
  WORKS_MANAGER: 'works_manager',
  MAINTENANCE_SUPERVISOR: 'maintenance_supervisor',
  MAINTENANCE_TECH: 'maintenance_tech',
  
  // Legal roles
  LEGAL_MANAGER: 'legal_manager',
  LEGAL_ASSISTANT: 'legal_assistant',
  COMPLIANCE_OFFICER: 'compliance_officer',
  
  // External roles
  PROPERTY_OWNER: 'property_owner',
  RENTER: 'renter',
  VENDOR: 'vendor',
  CONTRACTOR: 'contractor'
} as const

// Permission slugs as constants
export const PERMISSION_SLUGS = {
  // User management
  USERS_CREATE: 'users:create',
  USERS_READ: 'users:read',
  USERS_UPDATE: 'users:update',
  USERS_DELETE: 'users:delete',
  
  // Property management
  PROPERTIES_CREATE: 'properties:create',
  PROPERTIES_READ: 'properties:read',
  PROPERTIES_UPDATE: 'properties:update',
  PROPERTIES_DELETE: 'properties:delete',
  
  // Financial operations
  FINANCIAL_CREATE: 'financial:create',
  FINANCIAL_READ: 'financial:read',
  FINANCIAL_UPDATE: 'financial:update',
  FINANCIAL_DELETE: 'financial:delete',
  
  // Role management
  ROLES_CREATE: 'roles:create',
  ROLES_READ: 'roles:read',
  ROLES_UPDATE: 'roles:update',
  ROLES_DELETE: 'roles:delete',
  
  // System operations
  SYSTEM_ADMIN: 'system:admin',
  REPORTS_VIEW: 'reports:view'
} as const