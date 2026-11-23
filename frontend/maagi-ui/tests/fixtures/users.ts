/**
 * Test User Fixtures
 * 
 * Provides comprehensive test user data for role-based testing scenarios.
 * Each user represents a different UI profile and permission set.
 */

import { UIProfile, RoleCategory } from '@/types/roles'

export interface TestUser {
  email: string
  password: string
  firstName: string
  lastName: string
  roles: string[]
  uiProfile: UIProfile
  category: RoleCategory
  organizationId: string
  organizationType: 'agency' | 'individual_owner' | 'service_provider'
  permissions: string[]
  properties?: string[]
  specialAccess?: string[]
}

export const testUsers: Record<string, TestUser> = {
  // System Administrator
  systemAdmin: {
    email: 'admin@test.maagi.com',
    password: 'TestAdmin123!',
    firstName: 'System',
    lastName: 'Administrator',
    roles: ['system_admin'],
    uiProfile: UIProfile.ADMIN_DASHBOARD,
    category: RoleCategory.SYSTEM_ADMIN,
    organizationId: 'system',
    organizationType: 'agency',
    permissions: [
      'users:*',
      'roles:*',
      'organizations:*',
      'properties:*',
      'financial:*',
      'reports:*',
      'system:*'
    ],
    specialAccess: ['global_admin', 'system_configuration']
  },

  // Agency Manager
  agencyManager: {
    email: 'agency@test.maagi.com',
    password: 'TestAgency123!',
    firstName: 'Agency',
    lastName: 'Manager',
    roles: ['agency_manager'],
    uiProfile: UIProfile.AGENCY_DASHBOARD,
    category: RoleCategory.AGENCY,
    organizationId: 'agency-001',
    organizationType: 'agency',
    permissions: [
      'properties:read',
      'properties:write',
      'owners:read',
      'owners:write',
      'renters:read',
      'renters:write',
      'financial:read',
      'reports:read',
      'maintenance:read'
    ],
    properties: ['prop-001', 'prop-002', 'prop-003']
  },

  // Property Manager
  propertyManager: {
    email: 'property@test.maagi.com',
    password: 'TestProperty123!',
    firstName: 'Property',
    lastName: 'Manager',
    roles: ['property_manager'],
    uiProfile: UIProfile.PROPERTY_DASHBOARD,
    category: RoleCategory.PROPERTY_MANAGEMENT,
    organizationId: 'property-001',
    organizationType: 'agency',
    permissions: [
      'maintenance:*',
      'communication:*',
      'renters:read',
      'renters:write',
      'reports:read',
      'documents:read',
      'documents:write'
    ],
    properties: ['prop-001']
  },

  // Financial Manager
  financialManager: {
    email: 'financial@test.maagi.com',
    password: 'TestFinancial123!',
    firstName: 'Financial',
    lastName: 'Manager',
    roles: ['financial_manager'],
    uiProfile: UIProfile.FINANCIAL_DASHBOARD,
    category: RoleCategory.FINANCIAL,
    organizationId: 'agency-001',
    organizationType: 'agency',
    permissions: [
      'financial:*',
      'reports:*',
      'properties:read',
      'owners:read',
      'renters:read',
      'payments:*',
      'invoices:*'
    ],
    properties: ['prop-001', 'prop-002', 'prop-003']
  },

  // Property Owner
  propertyOwner: {
    email: 'owner@test.maagi.com',
    password: 'TestOwner123!',
    firstName: 'Property',
    lastName: 'Owner',
    roles: ['property_owner'],
    uiProfile: UIProfile.OWNER_PORTAL,
    category: RoleCategory.OWNER,
    organizationId: 'owner-001',
    organizationType: 'individual_owner',
    permissions: [
      'properties:read',
      'financial:read',
      'reports:read',
      'documents:read',
      'maintenance:read',
      'renters:read'
    ],
    properties: ['prop-004', 'prop-005']
  },

  // Vendor/Service Provider
  vendorUser: {
    email: 'vendor@test.maagi.com',
    password: 'TestVendor123!',
    firstName: 'Service',
    lastName: 'Provider',
    roles: ['vendor'],
    uiProfile: UIProfile.VENDOR_PORTAL,
    category: RoleCategory.VENDOR,
    organizationId: 'vendor-001',
    organizationType: 'service_provider',
    permissions: [
      'maintenance:read',
      'maintenance:update',
      'work_orders:*',
      'invoices:write',
      'communication:read',
      'communication:write'
    ],
    specialAccess: ['work_order_management']
  },

  // Renter/Tenant
  renterUser: {
    email: 'renter@test.maagi.com',
    password: 'TestRenter123!',
    firstName: 'John',
    lastName: 'Renter',
    roles: ['renter'],
    uiProfile: UIProfile.RENTER_PORTAL,
    category: RoleCategory.RENTER,
    organizationId: 'rental-001',
    organizationType: 'individual_owner',
    permissions: [
      'maintenance:create',
      'maintenance:read',
      'communication:read',
      'communication:write',
      'documents:read',
      'payments:read',
      'lease:read'
    ],
    properties: ['prop-001']
  },

  // Multi-role User (for testing role switching)
  multiRoleUser: {
    email: 'multi@test.maagi.com',
    password: 'TestMulti123!',
    firstName: 'Multi',
    lastName: 'Role',
    roles: ['property_manager', 'property_owner'],
    uiProfile: UIProfile.PROPERTY_DASHBOARD, // Primary role
    category: RoleCategory.PROPERTY_MANAGEMENT,
    organizationId: 'multi-001',
    organizationType: 'agency',
    permissions: [
      'maintenance:*',
      'communication:*',
      'properties:read',
      'financial:read',
      'reports:read'
    ],
    properties: ['prop-006', 'prop-007'],
    specialAccess: ['role_switching']
  }
}

export const testOrganizations = {
  'agency-001': {
    id: 'agency-001',
    name: 'Test Property Management Agency',
    type: 'agency',
    settings: {
      allowRoleSwitching: true,
      enableFinancialModule: true,
      enableMaintenanceModule: true
    }
  },
  'property-001': {
    id: 'property-001',
    name: 'Sunset Apartments',
    type: 'property',
    parentOrganization: 'agency-001'
  },
  'owner-001': {
    id: 'owner-001',
    name: 'Individual Property Owner',
    type: 'individual_owner'
  },
  'vendor-001': {
    id: 'vendor-001',
    name: 'Quality Maintenance Services',
    type: 'service_provider'
  }
}

export const testProperties = {
  'prop-001': {
    id: 'prop-001',
    name: 'Sunset Apartments - Unit 101',
    address: '123 Test Street, Test City, TC 12345',
    organizationId: 'agency-001',
    ownerId: 'owner-001',
    renterId: 'rental-001',
    status: 'occupied'
  },
  'prop-002': {
    id: 'prop-002',
    name: 'Sunset Apartments - Unit 102',
    address: '123 Test Street, Test City, TC 12345',
    organizationId: 'agency-001',
    ownerId: 'owner-001',
    status: 'vacant'
  },
  'prop-003': {
    id: 'prop-003',
    name: 'Sunset Apartments - Unit 103',
    address: '123 Test Street, Test City, TC 12345',
    organizationId: 'agency-001',
    ownerId: 'owner-001',
    status: 'maintenance'
  }
}

// Helper functions for test scenarios
export function getUserByRole(role: string): TestUser | undefined {
  return Object.values(testUsers).find(user => user.roles.includes(role))
}

export function getUsersByUIProfile(uiProfile: UIProfile): TestUser[] {
  return Object.values(testUsers).filter(user => user.uiProfile === uiProfile)
}

export function getUsersByCategory(category: RoleCategory): TestUser[] {
  return Object.values(testUsers).filter(user => user.category === category)
}

export function hasPermission(user: TestUser, permission: string): boolean {
  if (user.permissions.includes('*')) return true
  if (user.permissions.includes(permission)) return true
  
  const [resource, action] = permission.split(':')
  return user.permissions.includes(`${resource}:*`)
}

// Mock API responses for testing
export const mockApiResponses = {
  login: (email: string) => {
    const user = Object.values(testUsers).find(u => u.email === email)
    if (!user) return null
    
    return {
      user: {
        id: `user-${email.split('@')[0]}`,
        email: user.email,
        firstName: user.firstName,
        lastName: user.lastName,
        roles: user.roles,
        organizationId: user.organizationId
      },
      token: `mock-token-${Date.now()}`,
      refreshToken: `mock-refresh-${Date.now()}`,
      expiresIn: 3600
    }
  },
  
  userProfile: (userId: string) => {
    const email = `${userId.replace('user-', '')}@test.maagi.com`
    const user = testUsers[Object.keys(testUsers).find(key => testUsers[key].email === email) || '']
    
    return user ? {
      id: userId,
      email: user.email,
      firstName: user.firstName,
      lastName: user.lastName,
      roles: user.roles.map(role => ({
        slug: role,
        name: role.replace('_', ' ').replace(/\b\w/g, l => l.toUpperCase()),
        category: user.category,
        uiProfile: user.uiProfile,
        permissions: user.permissions
      })),
      organizationContext: {
        organizationId: user.organizationId,
        organizationType: user.organizationType
      },
      preferences: {
        language: 'en',
        layoutDensity: 'comfortable',
        theme: 'light'
      }
    } : null
  }
}