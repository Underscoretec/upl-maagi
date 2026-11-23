export interface User {
  id: string
  email: string
  firstName: string
  lastName: string
  phone?: string
  userType: UserType
  status: UserStatus
  tenantId: string
  lastLoginAt?: string
  emailVerifiedAt?: string
  preferredLanguage: string
  roles: Role[]
  permissions?: Record<string, string[]>
  metadata?: Record<string, any>  // User metadata including organization_name

  // Platform admin and role information (from backend authorization system)
  isPlatformAdmin?: boolean  // True if user has cross-tenant access (system tenant + admin role)
  roleSlugs?: string[]       // Array of role slugs for quick role checking
}

export interface Role {
  id: string
  name: string
  description: string
  permissions: Permission[]
  uiProfile?: string  // UI profile from backend (e.g., 'admin_dashboard')
}

export interface Permission {
  id: string
  name: string
  resource: string
  action: string
  scope: string
}

export type UserType = 
  | 'system_admin'
  | 'agency_admin'
  | 'agency_manager'
  | 'agent'
  | 'owner'
  | 'renter'
  | 'admin'
  | 'manager'

export type UserStatus = 
  | 'active'
  | 'inactive'
  | 'suspended'
  | 'pending'

export interface LoginCredentials {
  email: string
  password: string
  tenant_id?: string
}

export interface TenantOption {
  tenant_id: string
  tenant_name: string
  user_role: string
  user_role_slug?: string
}

export interface MultiTenantError {
  error: string
  code: string
  message: string
  details: {
    tenants: TenantOption[]
  }
}

export interface LoginResponse {
  accessToken: string
  refreshToken?: string
  user: User
  expiresIn?: number
  tenantName?: string
}

export interface TokenRefreshResponse {
  accessToken: string
  refreshToken?: string
  expiresIn?: number
}

export interface UserSession {
  id: string
  userId: string
  deviceInfo?: string
  ipAddress?: string
  userAgent?: string
  lastActivity: string
  createdAt: string
  isCurrent?: boolean
}

export interface RegisterRequest {
  email: string
  password: string
  firstName: string
  lastName: string
  phone?: string
  userType: UserType
}

export interface AuthState {
  user: User | null
  isAuthenticated: boolean
  isLoading: boolean
  permissions: Record<string, string[]>
  roles: Role[]
}

export interface PasswordResetRequest {
  email: string
}

export interface PasswordResetConfirm {
  token: string
  newPassword: string
  confirmPassword: string
}

export interface ChangePasswordRequest {
  currentPassword: string
  newPassword: string
  confirmPassword: string
}