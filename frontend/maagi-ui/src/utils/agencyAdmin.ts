/**
 * Roles with full agency administration — the agency owner (the gatekeeper)
 * holds every right the agency administrator has. Slugs and display names, since
 * the session carries either. Mirrors the backend's single definition
 * (internal/shared/domain/agency_roles.go): the API enforces the same set.
 */
export const AGENCY_ADMIN_ROLE_SLUGS = ['agency_admin', 'agency_owner'] as const

export const AGENCY_ADMIN_ROLES: readonly string[] = [
  ...AGENCY_ADMIN_ROLE_SLUGS,
  'Agency Administrator',
  'Agency Admin',
  'Agency Owner',
]
