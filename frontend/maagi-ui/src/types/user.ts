export interface Permission {
  id: string
  name: string
  slug?: string
  category?: string
  resource: string
  action: string
  scope: 'own' | 'team' | 'tenant' | 'global'
  description?: string
}

export interface Role {
  id: string
  name: string
  slug?: string
  description: string
  color: string
  permissions: Permission[]
  parentRoleId?: string
  isSystemRole: boolean
  tenantId: string
  userCount: number
  permissionCount?: number
  createdAt: string
  updatedAt: string
}

export interface NotificationSettings {
  email: boolean
  sms: boolean
  push: boolean
  marketing: boolean
  security: boolean
}

export interface SecuritySettings {
  twoFactorEnabled: boolean
  lastPasswordChange?: string
  passwordExpiryDays: number
  sessionTimeoutMinutes: number
  maxLoginAttempts: number
  loginNotifications: boolean
}

export interface UserProfile {
  avatar?: string
  bio?: string
  website?: string
  socialLinks?: {
    linkedin?: string
    twitter?: string
  }
  address?: {
    street: string
    city: string
    state: string
    postalCode: string
    country: string
  }
}

export interface ExtendedUser {
  id: string
  email: string
  firstName: string
  lastName: string
  phone?: string
  userType: 'owner' | 'renter' | 'manager' | 'admin' | 'system_admin'
  status: 'active' | 'inactive' | 'pending' | 'suspended' | 'invited'
  tenantId: string
  roles: Role[]
  permissions?: { [resource: string]: string[] }
  profile: UserProfile
  notifications: NotificationSettings
  security: SecuritySettings
  
  // Activity tracking
  lastLoginAt?: string
  lastActiveAt?: string
  loginCount: number
  createdAt: string
  updatedAt: string
  createdBy?: string
  
  // Computed fields
  fullName?: string
  initials?: string
  isOnline?: boolean
}

export interface UserFilters {
  search?: string
  userType?: string[]
  status?: string[]
  roles?: string[]
  tenantId?: string
  lastLoginBefore?: string
  lastLoginAfter?: string
  createdBefore?: string
  createdAfter?: string
  hasRole?: string
  hasPermission?: string
}

export interface UserSortOptions {
  field: 'name' | 'email' | 'userType' | 'status' | 'lastLoginAt' | 'createdAt'
  direction: 'asc' | 'desc'
}

export interface CreateUserRequest {
  email: string
  firstName: string
  lastName: string
  phone?: string
  userType: string
  roleIds: string[]
  profile?: Partial<UserProfile>
  notifications?: Partial<NotificationSettings>
  sendInvitation?: boolean
}

export interface UpdateUserRequest {
  firstName?: string
  lastName?: string
  phone?: string
  userType?: string
  status?: string
  roleIds?: string[]
  profile?: Partial<UserProfile>
  notifications?: Partial<NotificationSettings>
}

export interface BulkUserOperation {
  userIds: string[]
  operation: 'activate' | 'deactivate' | 'suspend' | 'delete' | 'assignRole' | 'removeRole'
  data?: any
}

export interface UserImportResult {
  success: number
  failed: number
  errors: string[]
  users: ExtendedUser[]
}

export interface LoginHistoryEntry {
  id: string
  userId: string
  timestamp: string
  ipAddress: string
  userAgent: string
  location?: string
  success: boolean
  failureReason?: string
  sessionId?: string
}

export interface UserSession {
  id: string
  userId: string
  device: string
  browser: string
  ipAddress: string
  location?: string
  createdAt: string
  lastActiveAt: string
  expiresAt: string
  isCurrent: boolean
}

export interface TwoFactorSetup {
  secret: string
  qrCode: string
  backupCodes: string[]
  setupComplete: boolean
}

// Role management types
export interface CreateRoleRequest {
  name: string
  description: string
  color: string
  permissions: string[]
  parentRoleId?: string
  tenantId: string
}

export interface UpdateRoleRequest {
  name?: string
  description?: string
  color?: string
  permissions?: string[]
  parentRoleId?: string
}