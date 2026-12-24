/**
 * Full agency administration: the agency administrator and the agency owner.
 * The same set as the backend's (internal/shared/domain/agency_roles.go), by
 * slug and by display name, because it accepts either.
 *
 * This only decides what the UI shows: the backend checks every request.
 */
const AGENCY_ADMIN_ROLES: ReadonlySet<string> = new Set([
  'agency_admin',
  'Agency Administrator',
  'Agency Admin',
  'agency_owner',
  'Agency Owner',
])

export const hasAgencyAdminRole = (roles: readonly string[]): boolean =>
  roles.some((role) => AGENCY_ADMIN_ROLES.has(role))
