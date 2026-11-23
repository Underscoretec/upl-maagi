/**
 * Role and UI profile types aligned with backend (internal/modules/user/domain/role.go,
 * docs/migration/UNIFIED_ROLE_MIGRATION_PLAN.md, auth handler login response).
 * Use these for type-safe show/hide and routing in the UI.
 */

/** Backend UI profiles – which dashboard/portal to show. From role.GetUIProfile() and login response. */
export const UI_PROFILES = [
  'admin_dashboard',
  'agency_dashboard',
  'financial_dashboard',
  'property_dashboard',
  'owner_portal',
  'renter_portal',
  'vendor_portal',
] as const

export type UIProfile = (typeof UI_PROFILES)[number]

/** Backend role categories. From role.SetCategory validCategories. */
export const ROLE_CATEGORIES = ['system', 'agency', 'external', 'service'] as const

export type RoleCategory = (typeof ROLE_CATEGORIES)[number]

/** Permission as returned by backend (role.permissions). */
export interface BackendPermission {
  id?: string
  name?: string
  slug?: string
  description?: string
  category?: string
  resource?: string
  action?: string
  scope?: string
  roles?: unknown
}

/** Role as returned by backend in login user.roles and user.primary_role. API sends snake_case (e.g. ui_profile). */
export interface BackendRole {
  id?: string
  name: string
  slug?: string
  description?: string
  is_system?: boolean
  category?: RoleCategory
  /** Backend sends this as string; normalize with toUIProfile() for typed UIProfile. */
  ui_profile?: string
  organization_level?: number
  department?: string
  permissions?: BackendPermission[]
  metadata?: Record<string, unknown>
  created_at?: string
  updated_at?: string
}

/** Normalized primary role reference we store on User (from primary_role). */
export interface UserRoleRef {
  slug?: string
  name?: string
  uiProfile?: UIProfile
}

/** Helper: check if a string is a valid UIProfile. */
export function isUIProfile(value: string): value is UIProfile {
  return UI_PROFILES.includes(value as UIProfile)
}

/** Helper: normalize API ui_profile (snake_case) to UIProfile. */
export function toUIProfile(value: string | undefined): UIProfile | undefined {
  if (!value) return undefined
  const normalized = value.toLowerCase().trim()
  return isUIProfile(normalized) ? normalized : undefined
}

/** Helper: check if a string is a valid RoleCategory. */
export function isRoleCategory(value: string): value is RoleCategory {
  return ROLE_CATEGORIES.includes(value as RoleCategory)
}
