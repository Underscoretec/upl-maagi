/**
 * Maps the backend's ui_profile to our three workspaces
 * (docs/DEVELOPMENT_GUIDE.md §1, §4).
 */

export const UI_PROFILES = [
  'admin_dashboard',
  'agency_dashboard',
  'property_dashboard',
  'financial_dashboard',
  'owner_portal',
  'renter_portal',
  'vendor_portal',
] as const
export type UIProfile = (typeof UI_PROFILES)[number]

export type Workspace = 'admin' | 'agency' | 'portal'

/** The backend sends lowercase snake_case; older data may use AGENCY_DASHBOARD or agency-dashboard. */
export function normalizeProfile(raw: string | null | undefined): UIProfile | null {
  if (!raw) return null
  const value = raw.trim().toLowerCase().replace(/-/g, '_')
  return (UI_PROFILES as readonly string[]).includes(value) ? (value as UIProfile) : null
}

export const AGENCY_PROFILES: UIProfile[] = [
  'agency_dashboard',
  'property_dashboard',
  'financial_dashboard',
]

export function workspaceOf(profile: UIProfile): Workspace {
  if (profile === 'admin_dashboard') return 'admin'
  if (AGENCY_PROFILES.includes(profile)) return 'agency'
  return 'portal'
}

/** Route name of each profile's landing page. */
export const HOME_ROUTE: Record<UIProfile, string> = {
  admin_dashboard: 'admin.home',
  agency_dashboard: 'agency.home',
  property_dashboard: 'agency.home',
  financial_dashboard: 'agency.home',
  owner_portal: 'portal.owner.home',
  renter_portal: 'portal.renter.home',
  vendor_portal: 'portal.vendor.home',
}
