import type { BackendRole, UserRoleRef, UIProfile } from './roles'

export interface LoginCredentials {
  email: string
  password: string
}

/** Normalized user after login. Authority comes from permissionSlugs only (auth store). */
export interface User {
  id: string
  email: string
  firstName: string
  lastName: string
  phone?: string
  userType?: string
  status?: string
  tenantId?: string
  preferredLanguage?: string
  /** Display only; never use for authority. */
  roles?: BackendRole[]
  /** Display only; never use for authority. */
  primaryRole?: UserRoleRef
  uiProfile?: UIProfile
  /** Authority: extracted once from primary_role.permissions[].slug at login. Use auth.permissions / auth.can() for checks. */
  permissionSlugs: string[]
  permissions?: Record<string, string[]>
  metadata?: Record<string, unknown>
}

/** @deprecated Use BackendRole from @/types/roles for API shape. This is kept for local Role usage. */
export interface Role {
  id?: string
  name: string
  slug?: string
  description?: string
  permissions?: Permission[]
}

export interface Permission {
  id?: string
  name?: string
  resource: string
  action: string
  scope?: string
}

export interface LoginResponse {
  accessToken: string
  refreshToken?: string
  expiresIn?: number
  user: User
}

export interface RegisterRequest {
  email: string
  password: string
  firstName: string
  lastName: string
  phone?: string
}

export interface TokenRefreshResponse {
  accessToken: string
  refreshToken?: string
}

export interface UserSession {
  id: string
  device?: string
  location?: string
  lastActive?: string
}

export interface AuthState {
  user: User | null
  accessToken: string | null
  refreshToken: string | null
  isLoading: boolean
  isInitialized: boolean
  lastError: string | null
}
